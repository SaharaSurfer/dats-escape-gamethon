#include <climits>
#include <cooperative_groups.h>
#include <cstdio>
#include <cstdlib>
#include <cuda_runtime.h>
#include <vector>

static void check(cudaError_t err) {
    if (err != cudaSuccess) {
        fprintf(stderr, "maze GPU field: %s\n", cudaGetErrorString(err));
        exit(1);
    }
}

__global__ void init(int size, const int *cost, int x, int y, int reach, int *dist,
                     int *stamp, int *front, int *counts) {
    const int i = blockIdx.x * blockDim.x + threadIdx.x;
    if (i >= size * size)
        return;
    bool seed =
        cost[i] > 0 && abs(i % size - x) <= reach && abs(i / size - y) <= reach;
    dist[i] = seed ? 0 : INT_MAX;
    stamp[i] = -1;
    if (seed)
        front[atomicAdd(counts, 1)] = i;
}

// Each launch is a complete weighted field. One frontier bit per vertex per
// generation bounds each queue at the number of grid cells even under ties.
__global__ void solve(int size, const int *cost, int *dist, int *stamp, int *q0,
                      int *q1, int *counts) {
    auto grid = cooperative_groups::this_grid();
    const int tid = blockIdx.x * blockDim.x + threadIdx.x;
    const int stride = gridDim.x * blockDim.x;
    for (int step = 0;; ++step) {
        int *current = step % 2 == 0 ? q0 : q1;
        int *next = step % 2 == 0 ? q1 : q0;
        int n = counts[step % 2];
        if (!n)
            break;
        // The previous turn read both counters before its closing barrier.
        if (tid == 0)
            counts[1 - step % 2] = 0;
        grid.sync();
        for (int j = tid; j < n; j += stride) {
            int p = current[j];
            int base = atomicAdd(dist + p, 0), x = p % size;
            int dest[4] = {x > 0 ? p - 1 : -1, x + 1 < size ? p + 1 : -1,
                           p >= size ? p - size : -1,
                           p + size < size * size ? p + size : -1};
            for (int v : dest) {
                if (v < 0 || !cost[v])
                    continue;
                int value = base + cost[v];
                if (atomicMin(dist + v, value) <= value)
                    continue;
                if (atomicExch(stamp + v, step) != step)
                    next[atomicAdd(counts + 1 - step % 2, 1)] = v;
            }
        }
        grid.sync();
    }
}

__global__ void unreachable(int *d, int n) {
    int i = blockDim.x * blockIdx.x + threadIdx.x;
    if (i < n && d[i] == INT_MAX)
        d[i] = -1;
}

int main() {
    cudaDeviceProp p;
    check(cudaGetDeviceProperties(&p, 0));
    if (!p.cooperativeLaunch) {
        fprintf(stderr, "GPU requires cooperative launch\n");
        return 1;
    }
    int fit;
    constexpr int threads = 128;
    check(cudaOccupancyMaxActiveBlocksPerMultiprocessor(&fit, solve, threads, 0));
    int blocks = p.multiProcessorCount * (fit < 2 ? fit : 2);
    int h[4], capacity = 0, *storage = nullptr;
    std::vector<int> host;
    for (;;) {
        size_t got = fread(h, 1, sizeof(h), stdin);
        if (!got && feof(stdin))
            break;
        if (got != sizeof(h) || h[0] <= 0 || h[0] > 2047)
            return 2;
        int size = h[0], n = size * size;
        host.resize(n);
        if (fread(host.data(), sizeof(int), n, stdin) != (size_t)n)
            return 2;
        if (capacity < n) {
            if (storage)
                check(cudaFree(storage));
            check(cudaMalloc(&storage, sizeof(int) * (5 * n + 2)));
            capacity = n;
        }
        int *cost = storage, *dist = cost + n, *stamp = dist + n, *q0 = stamp + n;
        int *q1 = q0 + n, *counts = q1 + n;
        check(cudaMemcpy(cost, host.data(), n * sizeof(int), cudaMemcpyHostToDevice));
        check(cudaMemset(counts, 0, 2 * sizeof(int)));
        init<<<(n + 255) / 256, 256>>>(size, cost, h[1], h[2], h[3], dist, stamp, q0,
                                       counts);
        check(cudaGetLastError());
        void *args[] = {&size, &cost, &dist, &stamp, &q0, &q1, &counts};
        check(cudaLaunchCooperativeKernel((void *)solve, blocks, threads, args));
        unreachable<<<(n + 255) / 256, 256>>>(dist, n);
        check(cudaGetLastError());
        check(cudaMemcpy(host.data(), dist, n * sizeof(int), cudaMemcpyDeviceToHost));
        if (fwrite(host.data(), sizeof(int), n, stdout) != (size_t)n ||
            fflush(stdout))
            return 3;
    }
    if (storage)
        check(cudaFree(storage));
}
