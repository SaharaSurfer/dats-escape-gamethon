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

constexpr int squad = 7, kinds = 6;
// A dash reaches 11 cells, boots add 2, and its path ends with the target's
// cell (docs/RULES.md, turn phase 3). The next dash is available on N+4.
constexpr int dashRange = 11, maxPath = dashRange + 2 + 1, dashCooldown = 4;
// Scripted opponents patrol ring 1 in groups of about three
// (postmortem/README.md, Fights); walked shows an enemy's last 4 cells.
constexpr int groupSize = 3, trail = 4;
// A squad with no mouse left returns on the sixth turn (docs/RULES.md).
constexpr int respawnWait = 6;
enum Item { coin, cheese, boots, belt, armor, cap };
enum Tile { wall, floorTile, portal, spawn, ringFloor };
enum Trap { none, hatch, teleport, rolling };
enum Action { waitAct, walkAct, turnAct, healAct, recallAct, dashAct };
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
// ready is the first turn the mouse may dash.
struct Mouse {
    int pos, hp, face, immune;
    Inventory bag;
    int ready;
};
// A dash names its target by the enemy's id; target is -1 otherwise.
struct Order {
    int sent, heal, face, invalid, equip, count, target, path[maxPath];
};
// An opponent: its body, a fresh id each life, the bits of our mice that
// see it, this turn's dash target (one of our mice, or -1) and path, and
// the cells it entered.
struct Enemy {
    Mouse body;
    int id, group, seen, target, count, path[maxPath], prev;
    int nwalked, walked[trail], killer, dealt;
};
// A group shares a patrol direction round ring 1 (+1 anticlockwise on
// screen) and the turn it returns on once all its mice are dead.
struct Group {
    int dir, respawn;
};
struct EnemySight {
    int id, pos, hp, face, ready, seen;
    Inventory bag;
    int nwalked, walked[trail];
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
// A hit taken comes from the attacker's cell pos; a hit given names the
// enemy and its hp after; side and blocked say how it landed. A kill's
// amount is the score after its point.
enum NoteKind {
    spawnDamage,
    hatchDamage,
    ballDamage,
    evacuation,
    penalty,
    hitTaken,
    killedByHit,
    hitGiven,
    kill,
    immunityGiven
};
enum Side { hitFront, hitFlank, hitBack };
enum Blocked { unblocked, shielded, armored };
struct Note {
    int kind, mouse, pos, amount, hp, points, side, blocked, enemy;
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
    int successfulParties, firstPartyExits, enemyDeaths, kills;
};
struct Arena {
    int w, n, limit, nstarts, nb, turn, born, nextSpawn, expeditionLosses;
    int expeditionExits, groupStart, eventCount, noteCount, sightCount;
    int ballSightCount;
    unsigned random;
    unsigned char *tiles, *traps, *loose, *visible;
    int *ready, *starts;
    // Opponents: ne mice in groups, the cells they may stand on (the outer
    // zone), the ring 1 cells among them, each cell's steps to ring 1 and
    // the enemy on it (index + 1).
    int ne, nring, nextId, enemySightCount;
    Enemy *enemies;
    Group *groups;
    EnemySight *enemySight;
    unsigned char *territory;
    int *ring, *home, *foe;
    Inventory *bags;
    Ball *balls;
    Sight *sight;
    BallSight *ballSight;
    Event *events;
    Note *notes;
    Mouse mice[squad];
    Move moves[squad];
    Order orders[squad];
    int path[squad][maxPath + 1], lengths[squad], last[squad], stopped[squad];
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
// taken reports a mouse of ours or an enemy on p.
RULE bool taken(Arena *a, int p) { return occupied(a, p) || a->foe[p]; }
RULE int speedOf(const Mouse &m) { return 5 + 2 * (m.bag.amount[boots] != 0); }
RULE int reachOf(const Mouse &m) {
    return dashRange + 2 * (m.bag.amount[boots] != 0);
}
// A hit along face on a mouse facing target lands on its back when both
// face the same way and on its front when they face each other.
RULE int sideOf(int face, int target) {
    return face == target ? hitBack : face == (target ^ 1) ? hitFront : hitFlank;
}
RULE int hitDamage(int side) {
    return side == hitFront ? 20 : side == hitFlank ? 30 : 50;
}
// moveEnemy puts enemy e on p, or takes it off the board for p < 0.
RULE void moveEnemy(Arena *a, int e, int p) {
    Enemy &x = a->enemies[e];
    if (a->foe[x.body.pos] == e + 1)
        a->foe[x.body.pos] = 0;
    if (p < 0)
        return;
    x.body.pos = p;
    a->foe[p] = e + 1;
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
                    taken(a, dest))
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
RULE bool ray(Arena *a, int p, int q, int face) {
    int dx = q % a->w - p % a->w, dy = q / a->w - p / a->w;
    int forward = face == 0 ? dx : face == 1 ? -dx : face == 2 ? dy : -dy;
    if (forward < 0)
        return false;
    int ax = abs(dx), ay = abs(dy), n = ax > ay ? ax : ay;
    for (int k = 1; k < n; k++) {
        int x = (2 * ax * k + n) / (2 * n), y = (2 * ay * k + n) / (2 * n);
        int v = p + (dx < 0 ? -x : x) + (dy < 0 ? -y : y) * a->w;
        if (!a->tiles[v] || taken(a, v))
            return false;
    }
    return true;
}
// sees reports that mouse m sees cell p: in its forward half, or from the
// next cell forward when it faces along the edge of a wall.
RULE bool sees(Arena *a, const Mouse &m, int p) {
    if (ray(a, m.pos, p, m.face))
        return true;
    int f = dirStep(m.face, a->w), front = m.pos + f;
    int side = abs(f) == 1 ? a->w : 1;
    if (!a->tiles[front] || taken(a, front))
        return false;
    return ((!a->tiles[m.pos + side] && a->tiles[front + side]) ||
            (!a->tiles[m.pos - side] && a->tiles[front - side])) &&
           ray(a, front, p, m.face);
}
RULE int enemyOf(Arena *a, int id) {
    for (int e = 0; e < a->ne; e++)
        if (a->enemies[e].id == id && a->enemies[e].body.hp > 0)
            return e;
    return -1;
}
// patrolStep is the next cell from p round ring 1 in direction dir, never
// back to prev: the neighbour on the ring that gains the most angle round
// the centre, or -1.
RULE int patrolStep(Arena *a, int p, int prev, int dir) {
    int c = a->w / 2, x = p % a->w - c, y = p / a->w - c, best = -1, gain = 0;
    for (int f = 0; f < 4; f++) {
        int d = dirStep(f, a->w), q = p + d;
        if (q == prev || a->territory[q] != 2)
            continue;
        int dx = d == 1 ? 1 : d == -1 ? -1 : 0, dy = (d - dx) / a->w;
        int g = dir * (x * dy - y * dx);
        if (g >= 0 && (best < 0 || g > gain)) {
            best = q;
            gain = g;
        }
    }
    return best;
}
// homeStep is a step from p towards ring 1 over the outer zone, or -1.
RULE int homeStep(Arena *a, int p) {
    for (int f = 0; f < 4; f++) {
        int q = p + dirStep(f, a->w);
        if (a->territory[q] && a->home[q] < a->home[p])
            return q;
    }
    return -1;
}
// route writes a shortest way from p to q over the outer zone, of at most
// limit steps, into path and returns its length, or -1.
RULE int route(Arena *a, int p, int q, int limit, int *path) {
    constexpr int r = dashRange + 2, side = 2 * r + 1;
    int from[side * side], depth[side * side], queue[side * side];
    for (int k = 0; k < side * side; k++)
        from[k] = -1;
    int x0 = p % a->w - r, y0 = p / a->w - r, head = 0, tail = 0;
    from[r * side + r] = p;
    depth[r * side + r] = 0;
    queue[tail++] = p;
    while (head < tail) {
        int c = queue[head++], k = (c / a->w - y0) * side + c % a->w - x0;
        if (c == q) {
            int n = depth[k];
            for (int s = n; s > 0; s--) {
                path[s - 1] = c;
                c = from[k];
                k = (c / a->w - y0) * side + c % a->w - x0;
            }
            return n;
        }
        if (depth[k] >= limit)
            continue;
        for (int f = 0; f < 4; f++) {
            int d = c + dirStep(f, a->w), dx = d % a->w - x0, dy = d / a->w - y0;
            if (dx < 0 || dy < 0 || dx >= side || dy >= side)
                continue;
            int kk = dy * side + dx;
            if (from[kk] >= 0 || !a->territory[d])
                continue;
            from[kk] = c;
            depth[kk] = depth[k] + 1;
            queue[tail++] = d;
        }
    }
    return -1;
}
// plan is the opponents' script. An enemy whose dash is ready strikes one
// of our mice it sees when the hit would land (not immune, not on a
// spawn), from a cell of the outer zone in reach: the hardest hit first,
// then the weakest mouse. Otherwise it closes in on such a mouse, or
// walks round ring 1, back to the ring first when it is off it.
RULE void plan(Arena *a) {
    for (int e = 0; e < a->ne; e++) {
        Enemy &x = a->enemies[e];
        Mouse &b = x.body;
        x.target = -1;
        x.count = 0;
        x.nwalked = 0;
        if (b.hp <= 0)
            continue;
        int best = -1, bestHit = 0, path[maxPath];
        for (int i = 0; i < squad && b.ready <= a->turn; i++) {
            Mouse &m = a->mice[i];
            int strike = m.pos - dirStep(b.face, a->w);
            if (m.hp <= 0 || m.immune || a->tiles[m.pos] == spawn ||
                manhattan(b.pos, strike, a->w) > reachOf(b) ||
                (strike != b.pos && (!a->territory[strike] || taken(a, strike))))
                continue;
            int hit = hitDamage(sideOf(b.face, m.face));
            if ((best >= 0 && (hit < bestHit ||
                               (hit == bestHit && m.hp >= a->mice[best].hp))) ||
                !sees(a, b, m.pos))
                continue;
            int n = route(a, b.pos, strike, reachOf(b), path);
            if (n < 0)
                continue;
            best = i;
            bestHit = hit;
            for (int k = 0; k < n; k++)
                x.path[k] = path[k];
            x.count = n;
        }
        if (best >= 0) {
            x.target = best;
            x.path[x.count++] = a->mice[best].pos;
            continue;
        }
        // One it sees but cannot strike yet, it closes in on: the nearest
        // free cell beside a mouse it could hit, within a dash's reach;
        // beside one, it stays.
        int near = reachOf(b) + 1;
        for (int i = 0; i < squad; i++) {
            Mouse &m = a->mice[i];
            if (m.hp <= 0 || m.immune || a->tiles[m.pos] == spawn ||
                manhattan(b.pos, m.pos, a->w) > reachOf(b) || !sees(a, b, m.pos))
                continue;
            for (int f = 0; f < 4; f++) {
                int c = m.pos + dirStep(f, a->w);
                if (!a->territory[c] || (c != b.pos && taken(a, c)))
                    continue;
                int n = route(a, b.pos, c, near - 1, path);
                if (n < 0)
                    continue;
                near = n;
                x.count = n < speedOf(b) ? n : speedOf(b);
                for (int k = 0; k < x.count; k++)
                    x.path[k] = path[k];
            }
        }
        if (near <= reachOf(b))
            continue;
        int p = b.pos, prev = x.prev, dir = a->groups[x.group].dir;
        while (x.count < speedOf(b)) {
            int q = a->territory[p] == 2 ? patrolStep(a, p, prev, dir) : homeStep(a, p);
            if (q < 0)
                break;
            x.path[x.count++] = q;
            prev = p;
            p = q;
        }
    }
}
RULE void trace(Enemy &x, int p) {
    if (x.nwalked == trail) {
        for (int k = 1; k < trail; k++)
            x.walked[k - 1] = x.walked[k];
        x.nwalked--;
    }
    x.walked[x.nwalked++] = p;
}
// strike deals mouse v the hit of an attacker facing face: none on an
// immune mouse or one on a spawn, none but its armour on one in armour.
RULE int strike(Arena *a, Mouse &v, int face, int &side, int &blocked) {
    side = sideOf(face, v.face);
    blocked = v.immune > 0 || a->tiles[v.pos] == spawn ? shielded
              : v.bag.amount[armor]                     ? armored
                                                        : unblocked;
    if (blocked == armored)
        v.bag.amount[armor] = 0;
    int dealt = blocked ? 0 : hitDamage(side);
    v.hp -= dealt;
    return dealt;
}
// dashes moves our dashing mice (aim[i] is the enemy each strikes) and the
// enemies that dash, in that order, each short of a cell another mouse
// stands on; then every hit lands at once. Our mice dash like a walk, but
// keep their facing; a trap on the way ends the dash without a hit.
RULE void dashes(Arena *a, const int *aim) {
    bool alive[squad], strikes[squad] = {};
    for (int i = 0; i < squad; i++) {
        Mouse &m = a->mice[i];
        Order &o = a->orders[i];
        Move &r = a->moves[i];
        if (aim[i] < 0)
            continue;
        if (m.immune) {
            a->notes[a->noteCount++] = {immunityGiven, i};
            m.immune = 0;
        }
        m.ready = a->turn + dashCooldown;
        a->stopped[i] = 1;
        int prev = m.pos;
        for (int j = 0; j + 1 < o.count; j++) {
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
        while (a->lengths[i] && a->path[i][a->lengths[i]] != m.pos &&
               taken(a, a->path[i][a->lengths[i]])) {
            a->lengths[i]--;
            r.reason = collision;
        }
        strikes[i] = true;
        for (int k = 1; k <= a->lengths[i]; k++) {
            int q = a->path[i][k];
            m.pos = q;
            r.steps++;
            a->stats.walked++;
            if (fire(a, i)) {
                a->lengths[i] = k;
                if (m.pos != q)
                    a->path[i][++a->lengths[i]] = m.pos;
                strikes[i] = false;
                break;
            }
        }
    }
    for (int e = 0; e < a->ne; e++) {
        Enemy &x = a->enemies[e];
        x.killer = -1;
        x.dealt = 0;
        if (x.target < 0 || x.body.hp <= 0)
            continue;
        x.body.ready = a->turn + dashCooldown;
        int n = x.count - 1;
        while (n > 0 && taken(a, x.path[n - 1]))
            n--;
        for (int k = 0; k < n; k++)
            trace(x, x.path[k]);
        if (n)
            moveEnemy(a, e, x.path[n - 1]);
    }
    // Hits land at once: a mouse killed in this phase still strikes.
    for (int i = 0; i < squad; i++) {
        Mouse &m = a->mice[i];
        alive[i] = m.hp > 0;
        strikes[i] = strikes[i] && alive[i] &&
                     a->enemies[aim[i]].body.hp > 0 &&
                     m.pos + dirStep(m.face, a->w) == a->enemies[aim[i]].body.pos;
    }
    for (int e = 0; e < a->ne; e++) {
        Enemy &x = a->enemies[e];
        int t = x.target;
        if (t < 0 || x.body.hp <= 0 || !alive[t] ||
            x.body.pos + dirStep(x.body.face, a->w) != a->mice[t].pos)
            continue;
        int side, blocked;
        int dealt = strike(a, a->mice[t], x.body.face, side, blocked);
        a->notes[a->noteCount++] = {hitTaken,          t,    x.body.pos, dealt,
                                    a->mice[t].hp, 0, side, blocked,    x.id};
    }
    for (int i = 0; i < squad; i++) {
        if (!strikes[i])
            continue;
        Mouse &m = a->mice[i];
        Enemy &x = a->enemies[aim[i]];
        int side, blocked;
        int dealt = strike(a, x.body, m.face, side, blocked);
        a->notes[a->noteCount++] = {hitGiven, i,    m.pos,   dealt, x.body.hp,
                                    0,        side, blocked, x.id};
        if (dealt > x.dealt) {
            x.killer = i;
            x.dealt = dealt;
        }
    }
    for (int i = 0; i < squad; i++)
        if (alive[i] && a->mice[i].hp <= 0) {
            a->notes[a->noteCount++] = {killedByHit, i};
            a->stats.enemyDeaths++;
            drop(a, i);
            if (a->moves[i].reason == ok)
                a->moves[i].reason = dead;
        }
    // Combat scores a point for the sole team with the most damage in the
    // lethal hit phase (docs/RULES.md): only our mice strike enemies.
    for (int e = 0; e < a->ne; e++) {
        Enemy &x = a->enemies[e];
        Mouse &b = x.body;
        if (x.killer < 0 || b.hp > 0)
            continue;
        a->stats.kills++;
        a->stats.score++;
        a->notes[a->noteCount++] = {kill, x.killer, b.pos, a->stats.score, 0,
                                    1,    0,        0,     x.id};
        for (int k = 0; k < kinds; k++)
            a->bags[b.pos].amount[k] += b.bag.amount[k];
        b.bag = {};
        moveEnemy(a, e, -1);
        bool wiped = true;
        for (int k = 0; k < a->ne; k++)
            wiped = wiped && (a->enemies[k].group != x.group ||
                              a->enemies[k].body.hp <= 0);
        if (wiped)
            a->groups[x.group].respawn = a->turn + respawnWait;
    }
}
// walkEnemies moves each enemy that did not dash along its patrol, short of
// any cell a mouse ends on.
RULE void walkEnemies(Arena *a) {
    for (int e = 0; e < a->ne; e++) {
        Enemy &x = a->enemies[e];
        int n = x.count;
        if (x.body.hp <= 0 || x.target >= 0)
            continue;
        while (n > 0 && taken(a, x.path[n - 1]))
            n--;
        if (!n)
            continue;
        for (int k = 0; k < n; k++)
            trace(x, x.path[k]);
        x.prev = n > 1 ? x.path[n - 2] : x.body.pos;
        x.body.face = faceOf(x.path[n - 1] - x.prev, a->w);
        moveEnemy(a, e, x.path[n - 1]);
    }
}
RULE void movement(Arena *a) {
    a->eventCount = 0;
    a->noteCount = 0;
    a->groupStart = living(a);
    bool recall = a->recall && a->groupStart <= 2;
    plan(a);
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
                   : o.count     ? (o.target ? dashAct : walkAct)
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
    int aim[squad];
    for (int i = 0; i < squad; i++) {
        Mouse &m = a->mice[i];
        Order &o = a->orders[i];
        Move &r = a->moves[i];
        aim[i] = -1;
        if (m.hp <= 0 || recall || a->stopped[i])
            continue;
        // A dash strikes an enemy this mouse saw, its path ending on the
        // enemy's cell, once the last dash has cooled down.
        int e = o.target ? enemyOf(a, o.target) : -1;
        bool dash = o.target;
        if (o.invalid || o.count > (dash ? reachOf(m) + 1 : speedOf(m)) ||
            o.heal < 0 || o.heal > m.bag.amount[cheese] ||
            (o.heal && (o.count || o.face >= 0 || dash)) ||
            (dash && (e < 0 || !(a->enemies[e].seen >> i & 1) ||
                      m.ready > a->turn || !o.count ||
                      o.path[o.count - 1] != a->enemies[e].body.pos))) {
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
        int prev = m.pos;
        for (int j = 0; j < o.count; j++) {
            if (prev >= 0 && o.path[j] >= 0 && manhattan(prev, o.path[j], a->w) != 1)
                r.reason = bad;
            prev = o.path[j];
        }
        if (r.reason == bad)
            continue;
        if (dash) {
            aim[i] = e;
            continue;
        }
        r.action = walkAct;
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
    dashes(a, aim);
    for (int i = 0; i < squad; i++) {
        Mouse &m = a->mice[i];
        Move &r = a->moves[i];
        if (m.hp <= 0 || !recall)
            continue;
        a->stats.recalls++;
        a->expeditionLosses++;
        m.hp = 0;
        m.bag = {};
        r.action = recallAct;
        r.reason = recalled;
    }
    for (;;) {
        bool trim[squad] = {};
        bool changed = false;
        for (int i = 0; i < squad; i++) {
            int len = a->lengths[i];
            if (!len || a->mice[i].hp <= 0 || a->stopped[i])
                continue;
            int dest = a->path[i][len];
            // An enemy keeps its cell: it moves after our mice.
            if (a->foe[dest])
                trim[i] = true;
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
    walkEnemies(a);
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
            !taken(a, p)) {
            a->loose[p] = kind + 1;
            return;
        }
    }
}
// loot fills m's inventory from its cell; ours counts the gear we pick up.
RULE void loot(Arena *a, Mouse &m, bool ours) {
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
        if (ours)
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
// regroup puts each group whose mice are all dead back once its respawn
// turn has come: three in a row on a random cell of ring 1, facing along
// their patrol. It tries again each turn while those cells are taken.
RULE void regroup(Arena *a) {
    for (int g = 0; g * groupSize < a->ne && a->nring; g++) {
        Enemy *x = a->enemies + g * groupSize;
        bool wiped = true;
        for (int k = 0; k < groupSize; k++)
            wiped = wiped && x[k].body.hp <= 0;
        if (!wiped || a->turn < a->groups[g].respawn)
            continue;
        int dir = pick(a, 2) ? 1 : -1, cells[groupSize];
        int p = a->ring[pick(a, a->nring)], prev = -1, k = 0;
        for (; k < groupSize && p >= 0 && !taken(a, p); k++) {
            cells[k] = p;
            int q = patrolStep(a, p, prev, -dir);
            prev = p;
            p = q;
        }
        if (k < groupSize)
            continue;
        a->groups[g] = {dir, 0};
        for (k = 0; k < groupSize; k++) {
            int ahead = k ? k - 1 : 0, behind = ahead + 1;
            x[k] = {};
            x[k].body = {cells[k], 100,
                         faceOf(cells[ahead] - cells[behind], a->w), 0, {}};
            x[k].id = ++a->nextId;
            x[k].group = g;
            x[k].target = -1;
            x[k].prev = k + 1 < groupSize ? cells[k + 1] : -1;
            a->foe[cells[k]] = g * groupSize + k + 1;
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
            loot(a, m, true);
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
    for (int e = 0; e < a->ne; e++)
        if (a->enemies[e].body.hp > 0)
            loot(a, a->enemies[e].body, false);
    if (a->groupStart && (!living(a) || a->turn == a->limit)) {
        int penalty = (a->stats.score * a->expeditionLosses + 199) / 200;
        a->stats.score -= penalty;
        a->stats.penalties += penalty;
        if (penalty)
            a->notes[a->noteCount++] = {NoteKind::penalty, -1, -1,
                                        a->expeditionLosses, 0, -penalty};
        if (!living(a))
            a->nextSpawn = a->turn + respawnWait;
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
    regroup(a);
}
RULE void observeCell(Arena *a, int p) {
    bool seen = false;
    for (auto &m : a->mice)
        if (m.hp > 0 && sees(a, m, p)) {
            seen = true;
            break;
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
// observeEnemies lists the enemies our mice see, each with the bits of
// the mice that see it.
RULE void observeEnemies(Arena *a) {
    a->enemySightCount = 0;
    for (int e = 0; e < a->ne; e++) {
        Enemy &x = a->enemies[e];
        Mouse &b = x.body;
        x.seen = 0;
        if (b.hp <= 0)
            continue;
        for (int i = 0; i < squad; i++)
            if (a->mice[i].hp > 0 && sees(a, a->mice[i], b.pos))
                x.seen |= 1 << i;
        if (!x.seen)
            continue;
        EnemySight &s = a->enemySight[a->enemySightCount++];
        s = {x.id, b.pos, b.hp, b.face, b.ready, x.seen, b.bag, x.nwalked, {}};
        for (int k = 0; k < x.nwalked; k++)
            s.walked[k] = x.walked[k];
    }
}
#ifdef __CUDACC__
__global__ void startKernel(Arena *a) {
    deploy(a);
    regroup(a);
}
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
__global__ void enemySightKernel(Arena *a) { observeEnemies(a); }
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
// patrolGround reads the opponents' ground, the outer zone (1) with ring 1
// on it (2), and measures every cell's steps to ring 1 across it.
static void patrolGround(Arena *a) {
    a->territory = alloc<unsigned char>(a->n);
    input(a->territory, a->n);
    a->home = alloc<int>(a->n);
    int *queue = alloc<int>(a->n), tail = 0;
    for (int p = 0; p < a->n; p++) {
        a->home[p] = a->n;
        if (a->territory[p] == 2) {
            a->home[p] = 0;
            queue[tail++] = p;
        }
    }
    a->nring = tail;
    a->ring = alloc<int>(tail);
    for (int k = 0; k < tail; k++)
        a->ring[k] = queue[k];
    for (int head = 0; head < tail; head++)
        for (int f = 0; f < 4; f++) {
            int p = queue[head], q = p + dirStep(f, a->w);
            if (a->territory[q] && a->home[q] == a->n) {
                a->home[q] = a->home[p] + 1;
                queue[tail++] = q;
            }
        }
    a->foe = alloc<int>(a->n);
}
int main() {
    int header[7];
    input(header, 7);
    int w = header[1], limit = header[2], starts = header[4], balls = header[5];
    int groups = header[6];
    if (header[0] != 0x4d5a5232 || w < 9 || w > 2047 || starts < 1 ||
        starts > w * w || balls < 0 || balls > w * w || limit < 1 || groups < 0 ||
        groups > 64)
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
    patrolGround(a);
    a->ne = groups * groupSize;
    a->enemies = alloc<Enemy>(a->ne);
    a->groups = alloc<Group>(groups);
    a->enemySight = alloc<EnemySight>(a->ne);
    a->visible = alloc<unsigned char>(a->n);
    a->sight = alloc<Sight>(a->n);
    a->ballSight = alloc<BallSight>(balls);
    a->events = alloc<Event>(squad * (balls + 2));
    // Per mouse two traps, spawn damage, an evacuation, a dash's immunity,
    // hit and death, and a ball each; a hit and a kill per enemy; a penalty.
    a->notes = alloc<Note>(squad * (balls + 7) + 2 * a->ne + 1);
#ifdef __CUDACC__
    fprintf(stderr, "arena backend: CUDA\n");
    startKernel<<<1, 1>>>(a);
    check(cudaDeviceSynchronize());
#else
    fprintf(stderr, "arena backend: CPU\n");
    deploy(a);
    regroup(a);
#endif
    for (int t = 1; t <= limit + 1; t++) {
        a->sightCount = 0;
        a->ballSightCount = 0;
        a->enemySightCount = 0;
        if (t <= limit) {
#ifdef __CUDACC__
            sightKernel<<<(w * w + 255) / 256, 256>>>(a);
            if (balls)
                ballSightKernel<<<(balls + 127) / 128, 128>>>(a);
            enemySightKernel<<<1, 1>>>(a);
            check(cudaDeviceSynchronize());
#else
            for (int i = 0; i < a->n; i++)
                observeCell(a, i);
            for (int i = 0; i < balls; i++)
                observeBall(a, i);
            observeEnemies(a);
#endif
        }
        int frame[] = {t,
                       a->stats.parties,
                       a->sightCount,
                       a->ballSightCount,
                       a->eventCount,
                       a->noteCount,
                       a->enemySightCount};
        output(frame, 7);
        output(a->mice, squad);
        output(a->moves, squad);
        output(&a->stats, 1);
        output(a->sight, a->sightCount);
        output(a->ballSight, a->ballSightCount);
        output(a->events, a->eventCount);
        output(a->notes, a->noteCount);
        output(a->enemySight, a->enemySightCount);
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
