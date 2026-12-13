// The same turn rules compile as CUDA device code or a scalar CPU reference.
// stdin/stdout carry little-endian 32-bit records to the production Go planner.
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>

#ifdef __CUDACC__
#include <cuda_runtime.h>
#define RULE __device__
static void check(cudaError_t err) {
    if (err != cudaSuccess) {
        fprintf(stderr, "CUDA: %s\n", cudaGetErrorString(err));
        exit(1);
    }
}
#else
#define RULE
#endif

constexpr int squad = 7, maxSteps = 7, kinds = 6;
enum Item { coin, cheese, boots, belt, armor, cap };
enum Tile { wall, floorTile, portal, spawn, ringFloor };
enum Trap { none, hatch, teleport, rolling };
enum Action { waitAct, walkAct, turnAct, healAct, recallAct };
enum Reason {
    ok,
    bad,
    blocked,
    spawnBlocked,
    collision,
    fell,
    jumped,
    dead,
    recalled,
    border
};
struct Inventory {
    int amount[kinds];
};
struct Mouse {
    int pos, hp, face, immune;
    Inventory bag;
};
struct Order {
    int sent, heal, face, invalid, equip, count, path[maxSteps];
};
struct Move {
    int action, reason, requested, steps, pos, face, alive, sent;
};
struct Event {
    int kind, pos, mouse;
};
// A note is what the server's team log says about a mouse: damage taken
// (amount, and hp after it) or an evacuation (amount in coins), and a
// trip's penalty (mouse -1, amount the mice lost). Points change the score.
enum NoteKind { spawnDamage, hatchDamage, ballDamage, evacuation, penalty };
struct Note {
    int kind, mouse, pos, amount, hp, points;
};
struct Ball {
    int pos, dir;
    int contact[squad];
};
struct Sight {
    int pos, terrain, loose;
    Inventory bag;
    int hasBag;
};
struct BallSight {
    int pos, dir;
};
struct Stats {
    int parties, evacuated, deaths, recalls, delivered, score, penalties;
    int firstExit, lastExit, lostCoins, walked, hatchHits, ballHits, teleports;
    int capBlocks, gearPicked, spawnDeaths, hatchDeaths, ballDeaths;
    int successfulParties, firstPartyExits;
};
struct Arena {
    int w, n, limit, nstarts, nb, turn, born, nextSpawn, expeditionLosses;
    int expeditionExits, groupStart, eventCount, noteCount, sightCount;
    int ballSightCount;
    unsigned random;
    unsigned char *tiles, *traps, *loose, *visible;
    int *ready, *starts;
    Inventory *bags;
    Ball *balls;
    Sight *sight;
    BallSight *ballSight;
    Event *events;
    Note *notes;
    Mouse mice[squad];
    Move moves[squad];
    Order orders[squad];
    int path[squad][maxSteps + 2], lengths[squad], last[squad], stopped[squad];
    Stats stats;
    int recall;
};

RULE int pick(Arena *a, int n) {
    unsigned x = a->random;
    x ^= x << 13;
    x ^= x >> 17;
    x ^= x << 5;
    a->random = x;
    return int(x % unsigned(n));
}
RULE int dirStep(int face, int w) {
    return face == 0 ? 1 : face == 1 ? -1 : face == 2 ? w : -w;
}
RULE int faceOf(int delta, int w) {
    return delta == 1 ? 0 : delta == -1 ? 1 : delta == w ? 2 : 3;
}
RULE int manhattan(int p, int q, int w) {
    return abs(p % w - q % w) + abs(p / w - q / w);
}
RULE int living(Arena *a) {
    int n = 0;
    for (auto &m : a->mice)
        n += m.hp > 0;
    return n;
}
RULE bool occupied(Arena *a, int p) {
    for (auto &m : a->mice)
        if (m.hp > 0 && m.pos == p)
            return true;
    return false;
}
RULE void deploy(Arena *a) {
    int room = a->starts[pick(a, a->nstarts)], positions[9], k = 0;
    for (int y = -1; y <= 1; y++)
        for (int x = -1; x <= 1; x++)
            positions[k++] = room + y * a->w + x;
    for (int i = 0; i < squad; i++) {
        int j = i + pick(a, 9 - i);
        int p = positions[j];
        positions[j] = positions[i];
        a->mice[i] = {p, 100, 3, 0, {}};
    }
    a->born = a->turn;
    a->expeditionLosses = 0;
    a->expeditionExits = 0;
    a->stats.parties++;
}
RULE void drop(Arena *a, int i) {
    Mouse &m = a->mice[i];
    for (int k = 0; k < kinds; k++)
        a->bags[m.pos].amount[k] += m.bag.amount[k];
    m.bag = {};
    a->stats.deaths++;
    a->expeditionLosses++;
}
RULE void damage(Arena *a, int i, int amount, int kind, int pos) {
    Mouse &m = a->mice[i];
    if (kind != none && m.bag.amount[cap]) {
        m.bag.amount[cap] = 0;
        a->stats.capBlocks++;
        return;
    }
    m.hp -= amount;
    int note = kind == hatch ? hatchDamage : kind == rolling ? ballDamage : spawnDamage;
    a->notes[a->noteCount++] = {note, i, pos, amount, m.hp, 0};
    if (m.hp <= 0) {
        if (kind == hatch)
            a->stats.hatchDeaths++;
        else if (kind == rolling)
            a->stats.ballDeaths++;
        else
            a->stats.spawnDeaths++;
        drop(a, i);
    }
}
RULE bool fire(Arena *a, int i) {
    Mouse &m = a->mice[i];
    int p = m.pos, type = a->traps[p];
    if (!type || a->ready[p] > a->turn)
        return false;
    a->ready[p] = a->turn + 5;
    a->events[a->eventCount++] = {type, p, i};
    if (type == hatch) {
        a->stats.hatchHits++;
        damage(a, i, 50, hatch, p);
        a->moves[i].reason = fell;
    } else {
        // A fresh random free cell within Euclidean radius 10, never a hatch
        // or a teleport (postmortem/README.md:125). Reservoir sampling gives
        // each legal landing equal probability.
        int candidate = p, count = 0;
        for (int dy = -10; dy <= 10; dy++)
            for (int dx = -10; dx <= 10; dx++) {
                int x = p % a->w + dx, y = p / a->w + dy;
                if (x < 0 || x >= a->w || y < 0 || y >= a->w ||
                    dx * dx + dy * dy > 100)
                    continue;
                int dest = y * a->w + x;
                if (!a->tiles[dest] || a->tiles[dest] == spawn || a->traps[dest] ||
                    occupied(a, dest))
                    continue;
                // Another mouse may already be committed to ending its move here.
                bool reserved = false;
                for (int j = 0; j < squad; j++)
                    if (j != i && a->last[j] == dest)
                        reserved = true;
                if (!reserved && pick(a, ++count) == 0)
                    candidate = dest;
            }
        m.pos = candidate;
        a->stats.teleports++;
        a->moves[i].reason = jumped;
    }
    return true;
}
RULE void movement(Arena *a) {
    a->eventCount = 0;
    a->noteCount = 0;
    a->groupStart = living(a);
    bool recall = a->recall && a->groupStart <= 2;
    for (int i = 0; i < squad; i++)
        a->last[i] = -1;
    for (int i = 0; i < squad; i++) {
        Mouse &m = a->mice[i];
        Order &o = a->orders[i];
        Move &r = a->moves[i];
        r = {};
        a->lengths[i] = 0;
        a->stopped[i] = 0;
        if (m.hp <= 0)
            continue;
        r.sent = o.sent || recall;
        r.requested = o.count;
        r.pos = m.pos;
        r.face = m.face;
        a->path[i][0] = m.pos;
        r.action = o.heal        ? healAct
                   : o.count     ? walkAct
                   : o.face >= 0 ? turnAct
                                 : waitAct;
        if (fire(a, i)) {
            if (m.pos != a->path[i][0])
                a->path[i][++a->lengths[i]] = m.pos;
            // Round 18542, turn 22: a surviving mouse can walk after the
            // hatch under it re-arms. Its completed move has no trap event.
            if (r.reason == fell && m.hp > 0) {
                r.reason = ok;
                a->eventCount--;
            } else {
                a->stopped[i] = 1;
            }
        }
    }
    for (int i = 0; i < squad; i++) {
        Mouse &m = a->mice[i];
        Move &r = a->moves[i];
        if (m.hp > 0 && a->turn - a->born >= 10 && a->tiles[m.pos] == spawn) {
            damage(a, i, 10, none, m.pos);
            if (m.hp <= 0 && r.reason == ok)
                r.reason = dead;
        }
    }
    for (int i = 0; i < squad; i++) {
        Mouse &m = a->mice[i];
        Order &o = a->orders[i];
        Move &r = a->moves[i];
        if (m.hp <= 0)
            continue;
        if (recall) {
            a->stats.recalls++;
            a->expeditionLosses++;
            m.hp = 0;
            m.bag = {};
            r.action = recallAct;
            r.reason = recalled;
            continue;
        }
        if (a->stopped[i])
            continue;
        int speed = 5 + 2 * (m.bag.amount[boots] != 0);
        if (o.invalid || o.count > speed || o.heal < 0 ||
            o.heal > m.bag.amount[cheese] || (o.heal && (o.count || o.face >= 0))) {
            r.reason = bad;
            continue;
        }
        if (o.heal) {
            r.action = healAct;
            if (m.hp < 100) {
                m.bag.amount[cheese] -= o.heal;
                int healed = m.hp + 50 * o.heal;
                m.hp = healed > 100 ? 100 : healed;
            }
            continue;
        }
        if (!o.count) {
            if (o.face >= 0) {
                m.face = o.face;
                r.action = turnAct;
            }
            continue;
        }
        r.action = walkAct;
        int prev = m.pos;
        for (int j = 0; j < o.count; j++) {
            if (prev >= 0 && o.path[j] >= 0 && manhattan(prev, o.path[j], a->w) != 1)
                r.reason = bad;
            prev = o.path[j];
        }
        if (r.reason == bad)
            continue;
        prev = m.pos;
        for (int j = 0; j < o.count; j++) {
            int q = o.path[j];
            if (q < 0 || q >= a->n) {
                r.reason = border;
                break;
            }
            if (a->tiles[q] == wall) {
                r.reason = blocked;
                break;
            }
            if (a->tiles[q] == spawn && a->tiles[prev] != spawn) {
                r.reason = spawnBlocked;
                break;
            }
            a->path[i][++a->lengths[i]] = q;
            prev = q;
            if (a->traps[q] && a->ready[q] <= a->turn)
                break;
        }
    }
    for (;;) {
        bool trim[squad] = {};
        bool changed = false;
        for (int i = 0; i < squad; i++) {
            int len = a->lengths[i];
            if (!len || a->mice[i].hp <= 0 || a->stopped[i])
                continue;
            int dest = a->path[i][len];
            for (int j = 0; j < squad; j++) {
                if (i == j || a->mice[j].hp <= 0)
                    continue;
                int other = a->lengths[j];
                if (dest == a->path[j][other] && (a->stopped[j] || other <= len))
                    trim[i] = true;
            }
        }
        for (int i = 0; i < squad; i++)
            if (trim[i]) {
                a->lengths[i]--;
                a->moves[i].reason = collision;
                changed = true;
            }
        if (!changed)
            break;
    }
    for (int i = 0; i < squad; i++)
        if (a->mice[i].hp > 0)
            a->last[i] = a->path[i][a->lengths[i]];
    for (int i = 0; i < squad; i++) {
        Mouse &m = a->mice[i];
        Move &r = a->moves[i];
        if (m.hp <= 0 || a->stopped[i])
            continue;
        for (int k = 1; k <= a->lengths[i]; k++) {
            int q = a->path[i][k];
            if (a->tiles[m.pos] == spawn && a->tiles[q] != spawn)
                m.immune = 8;
            m.face = faceOf(q - m.pos, a->w);
            m.pos = q;
            r.steps++;
            a->stats.walked++;
            if (fire(a, i)) {
                a->lengths[i] = k;
                if (m.pos != q)
                    a->path[i][++a->lengths[i]] = m.pos;
                a->last[i] = m.pos;
                break;
            }
        }
    }
}
RULE void roll(Arena *a, int b) {
    Ball &ball = a->balls[b];
    for (int i = 0; i < squad; i++)
        ball.contact[i] = -1;
    int sweep[7];
    for (int k = 0; k <= 6; k++) {
        if (k) {
            int d = dirStep(ball.dir, a->w);
            if (a->tiles[ball.pos + d] == wall) {
                ball.dir ^= 1;
                d = -d;
            }
            if (a->tiles[ball.pos + d] != wall)
                ball.pos += d;
        }
        sweep[k] = ball.pos;
    }
    for (int i = 0; i < squad; i++) {
        if (a->mice[i].hp <= 0)
            continue;
        for (int j = 0; j <= a->lengths[i] && ball.contact[i] < 0; j++)
            for (int p : sweep)
                if (a->path[i][j] == p) {
                    ball.contact[i] = j;
                    break;
                }
    }
}
RULE void replenish(Arena *a, int kind) {
    // OQ6: server replenishment is hidden; conserve the initial supply of loose loot.
    for (int tries = 0; tries < 128; tries++) {
        int p = pick(a, a->n);
        if ((a->tiles[p] == floorTile || a->tiles[p] == ringFloor) && !a->loose[p] &&
            !occupied(a, p)) {
            a->loose[p] = kind + 1;
            return;
        }
    }
}
RULE void loot(Arena *a, int i) {
    Mouse &m = a->mice[i];
    int p = m.pos;
    int loose = a->loose[p] - 1;
    for (int k = boots; k <= cap; k++) {
        if (!a->bags[p].amount[k] && loose != k)
            continue;
        if (m.bag.amount[k]) {
            // Swapping two identical items leaves one in each inventory.
            continue;
        }
        m.bag.amount[k] = 1;
        a->stats.gearPicked++;
        if (loose == k) {
            a->loose[p] = 0;
            replenish(a, k);
        } else
            a->bags[p].amount[k]--;
    }
    for (int k = coin; k <= cheese; k++) {
        int capacity = (k == coin ? 5 : 2) + 2 * m.bag.amount[belt];
        int free = capacity - m.bag.amount[k], avail = a->bags[p].amount[k];
        int take = free < avail ? free : avail;
        m.bag.amount[k] += take;
        a->bags[p].amount[k] -= take;
        if (loose == k && free > take) {
            m.bag.amount[k]++;
            a->loose[p] = 0;
            replenish(a, k);
        }
    }
}
RULE void finish(Arena *a) {
    for (int b = 0; b < a->nb; b++)
        for (int i = 0; i < squad; i++) {
            int step = a->balls[b].contact[i];
            Mouse &m = a->mice[i];
            if (step >= 0 && m.hp > 0) {
                int hit = a->path[i][step];
                a->events[a->eventCount++] = {rolling, hit, i};
                Move &r = a->moves[i];
                if (m.hp <= 75 && !m.bag.amount[cap] && r.reason != jumped) {
                    a->stats.walked -= r.steps - step;
                    r.steps = step;
                    r.reason = fell;
                    m.pos = hit;
                    m.face = step ? faceOf(hit - a->path[i][step - 1], a->w) : r.face;
                }
                a->stats.ballHits++;
                damage(a, i, 75, rolling, hit);
            }
        }
    for (int i = 0; i < squad; i++) {
        Mouse &m = a->mice[i];
        Move &r = a->moves[i];
        if (m.hp > 0) {
            // Spawn immunity counts the turn on which the mouse leaves.
            if (m.immune > 0)
                m.immune--;
            loot(a, i);
            if (a->tiles[m.pos] == portal) {
                int coins = m.bag.amount[coin], points = 1 + 15 * coins;
                a->notes[a->noteCount++] = {evacuation, i, m.pos, coins, m.hp, points};
                a->stats.score += points;
                a->stats.delivered += coins;
                if (!a->stats.evacuated)
                    a->stats.firstExit = a->turn;
                a->stats.lastExit = a->turn;
                a->stats.evacuated++;
                if (!a->expeditionExits++)
                    a->stats.successfulParties++;
                if (a->stats.parties == 1)
                    a->stats.firstPartyExits++;
                r.alive = 1;
                m.hp = 0;
                m.bag = {};
            } else
                r.alive = 1;
        }
        r.pos = m.pos;
        r.face = m.face;
    }
    if (a->groupStart && (!living(a) || a->turn == a->limit)) {
        int penalty = (a->stats.score * a->expeditionLosses + 199) / 200;
        a->stats.score -= penalty;
        a->stats.penalties += penalty;
        if (penalty)
            a->notes[a->noteCount++] = {NoteKind::penalty, -1, -1,
                                        a->expeditionLosses, 0, -penalty};
        if (!living(a))
            a->nextSpawn = a->turn + 6;
    }
    if (a->turn == a->limit)
        for (auto &m : a->mice)
            if (m.hp > 0) {
                a->stats.lostCoins += m.bag.amount[coin];
                m.bag.amount[coin] = 0;
            }
    a->turn++;
    if (a->turn <= a->limit && a->turn == a->nextSpawn)
        deploy(a);
}
RULE bool ray(Arena *a, int p, int q, int face) {
    int dx = q % a->w - p % a->w, dy = q / a->w - p / a->w;
    int forward = face == 0 ? dx : face == 1 ? -dx : face == 2 ? dy : -dy;
    if (forward < 0)
        return false;
    int ax = abs(dx), ay = abs(dy), n = ax > ay ? ax : ay;
    for (int k = 1; k < n; k++) {
        int x = (2 * ax * k + n) / (2 * n), y = (2 * ay * k + n) / (2 * n);
        int v = p + (dx < 0 ? -x : x) + (dy < 0 ? -y : y) * a->w;
        if (!a->tiles[v] || occupied(a, v))
            return false;
    }
    return true;
}
RULE void observeCell(Arena *a, int p) {
    bool seen = false;
    for (auto &m : a->mice) {
        if (m.hp <= 0)
            continue;
        if (ray(a, m.pos, p, m.face)) {
            seen = true;
            break;
        }
        int f = dirStep(m.face, a->w), front = m.pos + f;
        int side = abs(f) == 1 ? a->w : 1;
        if (!a->tiles[front] || occupied(a, front))
            continue;
        if ((!a->tiles[m.pos + side] && a->tiles[front + side]) ||
            (!a->tiles[m.pos - side] && a->tiles[front - side])) {
            if (ray(a, front, p, m.face)) {
                seen = true;
                break;
            }
        }
    }
    a->visible[p] = seen;
    if (!seen)
        return;
    Sight s = {p, a->tiles[p], a->loose[p], {}, 0};
    for (int k = 0; k < kinds; k++)
        if (a->bags[p].amount[k])
            s.hasBag = 1;
    if (s.loose > cheese + 1)
        s.hasBag = 1;
    if (s.hasBag && occupied(a, p)) {
        s.bag = a->bags[p];
        if (s.loose > cheese + 1)
            s.bag.amount[s.loose - 1]++;
    }
#ifdef __CUDA_ARCH__
    int i = atomicAdd(&a->sightCount, 1);
#else
    int i = a->sightCount++;
#endif
    a->sight[i] = s;
}
RULE void observeBall(Arena *a, int i) {
    Ball b = a->balls[i];
    if (!a->visible[b.pos])
        return;
#ifdef __CUDA_ARCH__
    int j = atomicAdd(&a->ballSightCount, 1);
#else
    int j = a->ballSightCount++;
#endif
    a->ballSight[j] = {b.pos, b.dir};
}
#ifdef __CUDACC__
__global__ void startKernel(Arena *a) { deploy(a); }
__global__ void moveKernel(Arena *a) { movement(a); }
__global__ void ballKernel(Arena *a) {
    int i = blockDim.x * blockIdx.x + threadIdx.x;
    if (i < a->nb)
        roll(a, i);
}
__global__ void finishKernel(Arena *a) { finish(a); }
__global__ void sightKernel(Arena *a) {
    int i = blockDim.x * blockIdx.x + threadIdx.x;
    if (i < a->n)
        observeCell(a, i);
}
__global__ void ballSightKernel(Arena *a) {
    int i = blockDim.x * blockIdx.x + threadIdx.x;
    if (i < a->nb)
        observeBall(a, i);
}
#endif
template <class T> static T *alloc(size_t count) {
    if (!count)
        count = 1;
    T *ptr = nullptr;
#ifdef __CUDACC__
    check(cudaMallocManaged(&ptr, count * sizeof(T)));
#else
    ptr = static_cast<T *>(malloc(count * sizeof(T)));
    if (!ptr)
        exit(1);
#endif
    memset(ptr, 0, count * sizeof(T));
    return ptr;
}
template <class T> static void input(T *p, size_t n) {
    if (fread(p, sizeof(T), n, stdin) != n) {
        fprintf(stderr, "short round input\n");
        exit(1);
    }
}
template <class T> static void output(const T *p, size_t n) {
    if (fwrite(p, sizeof(T), n, stdout) != n)
        exit(1);
}
int main() {
    int header[7];
    input(header, 7);
    int w = header[1], limit = header[2], starts = header[4], balls = header[5];
    if (header[0] != 0x4d5a5232 || w < 9 || w > 2047 || starts < 1 ||
        starts > w * w || balls < 0 || balls > w * w || limit < 1)
        return 2;
    Arena *a = alloc<Arena>(1);
    a->w = w;
    a->n = w * w;
    a->limit = limit;
    a->nb = balls;
    a->nstarts = starts;
    a->random = unsigned(header[3]) * 2u + 1u;
    a->turn = 1;
    a->tiles = alloc<unsigned char>(a->n);
    input(a->tiles, a->n);
    a->traps = alloc<unsigned char>(a->n);
    input(a->traps, a->n);
    a->loose = alloc<unsigned char>(a->n);
    input(a->loose, a->n);
    a->starts = alloc<int>(starts);
    input(a->starts, starts);
    a->bags = alloc<Inventory>(a->n);
    a->ready = alloc<int>(a->n);
    a->balls = alloc<Ball>(balls);
    for (int i = 0; i < balls; i++)
        input(&a->balls[i].pos, 2);
    a->visible = alloc<unsigned char>(a->n);
    a->sight = alloc<Sight>(a->n);
    a->ballSight = alloc<BallSight>(balls);
    a->events = alloc<Event>(squad * (balls + 2));
    // Two traps, spawn damage and an evacuation per mouse, and a penalty.
    a->notes = alloc<Note>(squad * (balls + 4) + 1);
#ifdef __CUDACC__
    fprintf(stderr, "arena backend: CUDA\n");
    startKernel<<<1, 1>>>(a);
    check(cudaDeviceSynchronize());
#else
    fprintf(stderr, "arena backend: CPU\n");
    deploy(a);
#endif
    for (int t = 1; t <= limit + 1; t++) {
        a->sightCount = 0;
        a->ballSightCount = 0;
        if (t <= limit) {
#ifdef __CUDACC__
            sightKernel<<<(w * w + 255) / 256, 256>>>(a);
            if (balls)
                ballSightKernel<<<(balls + 127) / 128, 128>>>(a);
            check(cudaDeviceSynchronize());
#else
            for (int i = 0; i < a->n; i++)
                observeCell(a, i);
            for (int i = 0; i < balls; i++)
                observeBall(a, i);
#endif
        }
        int frame[] = {t, a->stats.parties, a->sightCount, a->ballSightCount,
                       a->eventCount, a->noteCount};
        output(frame, 6);
        output(a->mice, squad);
        output(a->moves, squad);
        output(&a->stats, 1);
        output(a->sight, a->sightCount);
        output(a->ballSight, a->ballSightCount);
        output(a->events, a->eventCount);
        output(a->notes, a->noteCount);
        fflush(stdout);
        if (t > limit)
            break;
        input(&a->recall, 1);
        input(a->orders, squad);
#ifdef __CUDACC__
        moveKernel<<<1, 1>>>(a);
        if (balls)
            ballKernel<<<(balls + 127) / 128, 128>>>(a);
        finishKernel<<<1, 1>>>(a);
        check(cudaDeviceSynchronize());
#else
        movement(a);
        for (int i = 0; i < balls; i++)
            roll(a, i);
        finish(a);
#endif
    }
    return 0;
}
