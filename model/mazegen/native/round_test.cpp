// c++ -std=c++17 -I model/mazegen/native round_test.cpp -o round_test
#include <algorithm>
#include <cassert>
#include <initializer_list>
#define main arena_pipe_main
#include "round.cu"
#undef main

struct Board {
    static constexpr int w = 17, n = w * w;
    Arena a{};
    unsigned char tiles[n]{}, traps[n]{}, loose[n]{}, visible[n]{};
    Inventory bags[n]{};
    int ready[n]{}, foe[n]{}, start = 2 * w + 2;
    Event events[32]{};
    Note notes[64]{};
    Ball balls[2]{};
    Sight sights[n]{};
    // One group of opponents, the floor outside the spawn their ground.
    Enemy enemies[groupSize]{};
    Group groups[1]{};
    EnemySight enemySights[groupSize]{};
    unsigned char territory[n]{};
    int home[n]{}, ring[n]{};
    Board() {
        a.w = w;
        a.n = n;
        a.turn = 1;
        a.limit = 50;
        a.random = 97;
        a.tiles = tiles;
        a.traps = traps;
        a.loose = loose;
        a.bags = bags;
        a.ready = ready;
        a.foe = foe;
        a.events = events;
        a.notes = notes;
        a.balls = balls;
        a.starts = &start;
        a.nstarts = 1;
        a.visible = visible;
        a.sight = sights;
        a.enemies = enemies;
        a.groups = groups;
        a.enemySight = enemySights;
        a.territory = territory;
        a.home = home;
        a.ring = ring;
        for (int p = 0; p < n; ++p)
            if (p % w > 0 && p % w < w - 1 && p / w > 0 && p / w < w - 1)
                tiles[p] = territory[p] = floorTile;
        for (int y = 1; y <= 3; y++)
            for (int x = 1; x <= 3; x++) {
                tiles[cell(x, y)] = spawn;
                territory[cell(x, y)] = 0;
            }
        for (auto &o : a.orders)
            o.face = -1;
    }
    int cell(int x, int y) const { return y * w + x; }
    Mouse &mouse(int i, int p, int hp = 100) {
        a.mice[i] = {p, hp, 3, 0, {}};
        return a.mice[i];
    }
    Enemy &enemy(int e, int p, int face, int hp = 100) {
        a.ne = groupSize;
        auto &x = enemies[e];
        x = {};
        x.body = {p, hp, face, 0, {}};
        x.id = e + 1;
        x.target = x.prev = -1;
        foe[p] = e + 1;
        return x;
    }
    void path(int i, std::initializer_list<int> cells) {
        auto &o = a.orders[i];
        o = {};
        o.face = -1;
        o.sent = 1;
        o.count = cells.size();
        std::copy(cells.begin(), cells.end(), o.path);
    }
    void tick() {
        movement(&a);
        for (int i = 0; i < a.nb; i++)
            roll(&a, i);
        finish(&a);
        for (auto &o : a.orders) {
            o = {};
            o.face = -1;
        }
        a.recall = 0;
    }
};

static void gearAndHealing() {
    Board b;
    int p = b.cell(5, 6);
    auto &m = b.mouse(0, p, 70);
    auto &g = b.bags[p];
    for (int k = boots; k <= cap; k++)
        g.amount[k] = 2;
    g.amount[coin] = 9;
    g.amount[cheese] = 6;
    b.tick();
    for (int k = boots; k <= cap; k++)
        assert(m.bag.amount[k] == 1 && g.amount[k] == 1);
    assert(m.bag.amount[coin] == 7 && g.amount[coin] == 2);
    assert(m.bag.amount[cheese] == 4 && g.amount[cheese] == 2);
    b.path(0, {p + 1, p + 2, p + 3, p + 4, p + 5, p + 6, p + 7});
    b.tick();
    assert(m.pos == p + 7 && b.a.moves[0].steps == 7);
    b.a.orders[0].heal = 2;
    b.tick();
    assert(m.hp == 100 && m.bag.amount[cheese] == 2);
    b.a.orders[0].heal = 2;
    b.tick();
    assert(m.bag.amount[cheese] == 2);
    // A cap absorbs one hit. Armor cannot absorb hatch or ball damage.
    damage(&b.a, 0, 50, hatch, m.pos);
    assert(m.hp == 100 && m.bag.amount[cap] == 0 && m.bag.amount[armor] == 1);
    damage(&b.a, 0, 75, rolling, m.pos);
    assert(m.hp == 25 && m.bag.amount[armor] == 1);
    damage(&b.a, 0, 50, hatch, m.pos);
    assert(m.hp <= 0 && b.a.stats.deaths == 1 && b.a.stats.hatchDeaths == 1);
    // The team log notes the damage taken, not the hit the cap absorbed.
    assert(b.a.noteCount == 2 && b.notes[0].kind == ballDamage &&
           b.notes[0].amount == 75 && b.notes[0].hp == 25 &&
           b.notes[1].kind == hatchDamage && b.notes[1].hp <= 0);
    for (int k = 0; k < kinds; k++)
        assert(!m.bag.amount[k]);
    assert(b.bags[p + 7].amount[coin] == 7 && b.bags[p + 7].amount[cheese] == 2);
    assert(b.bags[p + 7].amount[armor] == 1);
}

static void hatchAndTeleport() {
    Board b;
    int t = b.cell(8, 8);
    auto &a = b.mouse(0, t - 1);
    auto &other = b.mouse(1, t + 2);
    b.traps[t] = hatch;
    // Both routes would cross the hatch. After truncation the shortest
    // route owns it; the second mouse falls back without triggering it.
    b.path(0, {t, t + 1});
    b.path(1, {t + 1, t, t - 1});
    b.tick();
    assert(a.pos == t && a.hp == 50 && b.a.moves[0].steps == 1);
    assert(other.pos == t + 1 && other.hp == 100 && b.a.moves[1].reason == collision);
    assert(b.a.eventCount == 1 && b.events[0].kind == hatch && b.ready[t] == 6);
    while (b.a.turn < 6)
        b.tick();
    b.tick();
    assert(a.hp <= 0 && b.a.stats.hatchHits == 2);

    Board survivor;
    int under = survivor.cell(4, 8);
    auto &walking = survivor.mouse(0, under);
    survivor.traps[under] = hatch;
    survivor.path(0, {under + 1, under + 2, under + 3, under + 4, under + 5});
    survivor.tick();
    assert(walking.hp == 50 && walking.pos == under + 5);
    assert(survivor.a.moves[0].reason == ok && survivor.a.moves[0].steps == 5);
    assert(survivor.a.eventCount == 0 && survivor.a.stats.hatchHits == 1);

    Board d;
    int home = d.cell(7, 8), entrance = home + 1;
    auto &m = d.mouse(0, home);
    m.bag.amount[cap] = 1;
    auto &stander = d.mouse(1, entrance + 1);
    d.traps[entrance] = teleport;
    d.path(0, {entrance, entrance + 1});
    d.tick();
    int dx = m.pos % d.w - entrance % d.w, dy = m.pos / d.w - entrance / d.w;
    assert(m.pos != entrance && m.pos != stander.pos && dx * dx + dy * dy <= 100);
    assert(m.hp == 100 && m.bag.amount[cap] == 1);
    assert(d.events[0].pos == entrance && d.a.moves[0].steps == 1);
}

// Throws land on a fresh random free cell within Euclidean radius 10, never
// on a hatch or a teleport, however dense the traps around the teleport.
static void teleportLandings() {
    Board b;
    int entrance = b.cell(8, 8), home = entrance - 1;
    for (int p = 0; p < b.n; p++)
        if (b.tiles[p] == floorTile && p != home && (p % b.w + p / b.w) % 2 == 0)
            b.traps[p] = (p % b.w) % 4 == 0 ? hatch : teleport;
    b.traps[entrance] = teleport;
    bool landed[Board::n] = {};
    int distinct = 0;
    for (int k = 0; k < 200; k++) {
        auto &m = b.mouse(0, home);
        b.ready[entrance] = 0;
        b.path(0, {entrance});
        movement(&b.a);
        int dx = m.pos % b.w - 8, dy = m.pos / b.w - 8;
        assert(b.a.moves[0].reason == jumped && dx * dx + dy * dy <= 100);
        assert(!b.traps[m.pos] && b.tiles[m.pos] != wall && b.tiles[m.pos] != spawn);
        distinct += !landed[m.pos];
        landed[m.pos] = true;
    }
    // About 90 legal cells: each throw draws afresh.
    assert(distinct > 50);
}

static void spawnImmunity() {
    Board b;
    auto &m = b.mouse(squad - 1, b.cell(3, 3));
    b.path(squad - 1, {b.cell(4, 3)});
    b.tick();
    for (int turns = 7; turns > 0; --turns) {
        assert(m.immune == turns);
        b.tick();
    }
    assert(m.immune == 0);
}

static void recallAndScore() {
    Board b;
    int p = b.cell(6, 7);
    b.a.stats.parties = 1;
    b.a.stats.score = 105;
    auto &m = b.mouse(0, p);
    m.bag.amount[coin] = 3;
    b.mouse(1, p + 1);
    b.mouse(2, p + 2);
    b.a.recall = 1;
    b.tick();
    assert(living(&b.a) == 3);
    b.tiles[p + 2] = portal;
    b.tick();
    assert(b.a.stats.evacuated == 1 && b.a.stats.score == 106);
    b.a.recall = 1;
    int end = b.a.turn;
    b.tick();
    assert(!living(&b.a) && b.a.stats.recalls == 2 && b.a.stats.penalties == 2);
    assert(b.a.stats.score == 104 && b.bags[p].amount[coin] == 0);
    for (int i = 0; i < 5; i++) {
        assert(!living(&b.a));
        b.tick();
    }
    assert(living(&b.a) == squad && b.a.turn == end + 6 && b.a.stats.parties == 2);
    for (auto &newMouse : b.a.mice) {
        assert(newMouse.hp == 100 && newMouse.face == 3 &&
               b.tiles[newMouse.pos] == spawn);
        for (auto &other : b.a.mice)
            if (&other != &newMouse)
                assert(other.pos != newMouse.pos);
        for (int count : newMouse.bag.amount)
            assert(!count);
    }
    for (int k = 0; k < 10; k++)
        b.tick();
    assert(b.a.mice[0].hp == 100);
    b.tick();
    assert(b.a.mice[0].hp == 90);

    Board last;
    last.a.limit = 1;
    last.a.stats.score = 50;
    last.a.expeditionLosses = 2;
    auto &delivered = last.mouse(0, p), &survivor = last.mouse(1, p + 1);
    last.tiles[p] = portal;
    delivered.bag.amount[coin] = 2;
    last.loose[p] = coin + 1;
    survivor.bag.amount[coin] = 4;
    last.tick();
    assert(last.a.stats.score == 95 && last.a.stats.penalties == 1);
    assert(last.a.stats.delivered == 3 && last.a.stats.lostCoins == 4);
    assert(last.a.stats.firstExit == 1 && last.a.stats.lastExit == 1);
    assert(last.a.stats.evacuated == 1 && last.a.stats.deaths == 0 &&
           living(&last.a) == 1);
    assert(std::count(last.loose, last.loose + last.n, (unsigned char)(coin + 1)) ==
           1);
}

static void visibilityAndBall() {
    Board b;
    int p = b.cell(4, 8);
    auto &m = b.mouse(0, p);
    m.face = 0;
    b.bags[p + 2].amount[cap] = 1;
    observeCell(&b.a, p + 2);
    assert(b.sights[0].hasBag && b.sights[0].bag.amount[cap] == 0);
    // The full bag only becomes visible once a mouse is on its tile.
    m.pos = p + 2;
    observeCell(&b.a, p + 2);
    assert(b.sights[1].bag.amount[cap] == 1);
    m.pos = p;
    m.bag.amount[cap] = 1;
    b.a.nb = 1;
    b.balls[0].pos = p + 7;
    b.balls[0].dir = 1;
    b.path(0, {p + 1, p + 2, p + 3});
    b.tick();
    assert(b.a.stats.ballHits == 1 && b.a.stats.capBlocks == 1 && m.hp == 100);
    assert(!m.bag.amount[cap]);
}

static void simultaneousStartHazard() {
    for (int walker = 0; walker <= 1; ++walker) {
        Board b;
        int p = b.cell(6, 7);
        b.mouse(walker, p - 1);
        b.mouse(1 - walker, p, 50);
        b.traps[p] = hatch;
        b.path(walker, {p, p + 1});
        b.path(1 - walker, {p + 1, p + 2});
        b.tick();
        assert(b.a.moves[walker].steps == 2 && b.a.mice[walker].pos == p + 1);
        assert(b.a.moves[1 - walker].action == walkAct);
        assert(b.a.moves[1 - walker].reason == fell && !b.a.moves[1 - walker].alive);
    }
}

static void lethalBallDropsAtContact() {
    Board b;
    int p = b.cell(4, 8);
    auto &m = b.mouse(0, p, 50);
    m.bag.amount[coin] = 3;
    b.a.nb = 1;
    b.balls[0].pos = p + 1 - b.w;
    b.balls[0].dir = 2;
    b.path(0, {p + 1, p + 2, p + 3});
    b.tick();
    const auto &r = b.a.moves[0];
    assert(r.steps == 1 && r.reason == fell && r.pos == p + 1 && !r.alive);
    assert(b.bags[p + 1].amount[coin] == 3 && b.bags[p + 3].amount[coin] == 0);
}

// An enemy whose dash is ready strikes a mouse it sees from the cell before
// it, keeping its facing; it strikes again once the dash has cooled down,
// and meanwhile closes in. It spares an immune mouse; armour takes a hit.
static void enemyDashes() {
    Board b;
    int p = b.cell(10, 8);
    auto &m = b.mouse(0, p);
    auto &x = b.enemy(0, p - 4, 0);
    b.tick();
    assert(m.hp == 70 && x.body.pos == p - 1 && x.body.face == 0);
    assert(x.body.ready == 5 && x.nwalked == 3 && x.walked[2] == p - 1);
    const Note &n = b.notes[0];
    assert(b.a.noteCount == 1 && n.kind == hitTaken && n.pos == p - 1 &&
           n.amount == 30 && n.hp == 70 && n.side == hitFlank && n.enemy == 1);
    for (int k = 0; k < 3; k++)
        b.tick();
    assert(m.hp == 70);
    m.face = 0;
    b.tick();
    assert(m.hp == 20 && b.notes[0].side == hitBack);
    b.a.turn = x.body.ready;
    m.bag.amount[coin] = 2;
    b.tick();
    assert(m.hp <= 0 && b.a.stats.enemyDeaths == 1 && b.a.stats.deaths == 1);
    assert(b.notes[1].kind == killedByHit && b.bags[p].amount[coin] == 2);

    Board immune;
    auto &spared = immune.mouse(0, p);
    spared.immune = 3;
    auto &idle = immune.enemy(0, p - 4, 0);
    immune.tick();
    assert(spared.hp == 100 && idle.body.ready == 0);

    Board cooling;
    cooling.mouse(0, p);
    auto &hunter = cooling.enemy(0, p - 6, 0);
    hunter.body.ready = 99;
    cooling.tick();
    assert(hunter.body.pos == p - 1 && cooling.a.noteCount == 0);
    cooling.tick();
    assert(hunter.body.pos == p - 1);

    Board armoured;
    auto &guarded = armoured.mouse(0, p);
    guarded.bag.amount[armor] = 1;
    armoured.enemy(0, p - 1, 0);
    armoured.tick();
    assert(guarded.hp == 100 && !guarded.bag.amount[armor]);
    assert(armoured.notes[0].blocked == armored && armoured.notes[0].amount == 0);
}

// Our dash keeps the mouse's facing and ends its immunity; a kill scores a
// point and drops the enemy's bag. A dash before the cooldown is invalid.
static void ourDashes() {
    Board b;
    int p = b.cell(6, 8);
    auto &m = b.mouse(0, p);
    m.face = 0;
    m.immune = 2;
    auto &x = b.enemy(0, p + 3, 0, 50);
    x.body.bag.amount[coin] = 2;
    x.body.ready = 99;
    observeEnemies(&b.a);
    assert(b.a.enemySightCount == 1 && b.enemySights[0].seen == 1);
    b.path(0, {p + 1, p + 2, p + 3});
    b.a.orders[0].target = x.id;
    b.tick();
    assert(m.pos == p + 2 && m.face == 0 && !m.immune && m.ready == 5);
    assert(b.a.moves[0].action == dashAct && b.a.moves[0].steps == 2);
    assert(b.a.noteCount == 3 && b.notes[0].kind == immunityGiven &&
           b.notes[1].kind == hitGiven && b.notes[1].amount == 50 &&
           b.notes[1].side == hitBack && b.notes[2].kind == kill &&
           b.notes[2].amount == 1 && b.notes[2].enemy == 1);
    assert(b.a.stats.kills == 1 && b.a.stats.score == 1 && x.body.hp <= 0);
    assert(b.bags[p + 3].amount[coin] == 2 && !b.foe[p + 3]);
    assert(b.groups[0].respawn == 1 + respawnWait);

    Board c;
    auto &n = c.mouse(0, p);
    n.face = 0;
    auto &y = c.enemy(0, p + 1, 1);
    y.body.bag.amount[armor] = 1;
    y.body.ready = 99;
    for (int k = 0; k < 2; k++) {
        observeEnemies(&c.a);
        c.path(0, {p + 1});
        c.a.orders[0].target = y.id;
        c.tick();
    }
    assert(y.body.hp == 100 && !y.body.bag.amount[armor]);
    assert(c.a.moves[0].reason == bad && n.ready == 5);
}

// A group returns three in a row on ring 1, facing along its patrol, six
// turns after its last mouse died, and walks round the ring.
static void patrol() {
    Board b;
    for (int p = 0; p < b.n; p++)
        if (std::max(abs(p % b.w - 8), abs(p / b.w - 8)) == 4) {
            b.territory[p] = 2;
            b.ring[b.a.nring++] = p;
        }
    b.a.ne = groupSize;
    regroup(&b.a);
    for (int k = 0; k < groupSize; k++) {
        auto &x = b.enemies[k].body;
        assert(x.hp == 100 && b.territory[x.pos] == 2 && b.foe[x.pos] == k + 1);
        if (k)
            assert(x.pos + dirStep(x.face, b.w) == b.enemies[k - 1].body.pos);
    }
    for (int t = 0; t < 20; t++) {
        int was = b.enemies[0].body.pos;
        b.tick();
        for (auto &x : b.enemies)
            assert(b.territory[x.body.pos] == 2 && b.foe[x.body.pos]);
        assert(b.enemies[0].body.pos != was && b.enemies[0].nwalked == 4);
    }
    for (int k = 0; k < groupSize; k++) {
        b.enemies[k].body.hp = 0;
        moveEnemy(&b.a, k, -1);
    }
    b.groups[0].respawn = b.a.turn + respawnWait;
    for (int t = 0; t < respawnWait; t++) {
        assert(b.enemies[0].body.hp == 0);
        b.tick();
    }
    assert(b.enemies[0].body.hp == 100 && b.enemies[0].id == groupSize + 1);
}

int main() {
    enemyDashes();
    ourDashes();
    patrol();
    simultaneousStartHazard();
    lethalBallDropsAtContact();
    gearAndHealing();
    hatchAndTeleport();
    teleportLandings();
    spawnImmunity();
    recallAndScore();
    visibilityAndBall();
    puts("solo arena rule tests passed");
}
