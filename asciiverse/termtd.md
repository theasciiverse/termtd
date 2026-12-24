**THE HEROES ARE ON THE STAIRS. THE DRAGON CAN'T FIGHT ANYMORE. YOU HAVE A HAMMER.**

Grak wakes in a ruined village, and no one answers when he calls. The next village is the same. In the capital, under the Rotunda, he finds the only one left: Malgrath, a dragon lying beside his hoard, too badly hurt to fight again. The heroes' guild burned the villages, and they're coming back for the rest. Grak is a carpenter. So he does what a carpenter does: he asks for timber, iron and a little of that gold, and he starts to build.

This is tower defense seen from the monsters' side. Twenty expeditions march down the road, and everyone who gets through takes a piece out of Malgrath. You spend his gold, grudgingly given, on the kin who come to help: an Orc Gunner who used to mend pots, a Frost Mage from the northern passes, two gnolls with slings and stolen chickens, goblin sappers who build mines out of old kettles, an ogre who hooks heroes and drags them back up the road for a second helping.

The guild learns, and so must you. Rogues dodge bullets until frost slows them. Paladin plate shrugs off shot and arrows, so bring the cannon. A Centurion's ward eats lightning. Kill a Necromancer and two Squires climb out of his robes. And in wave fifteen the others make room on the stairs for **the Player**, a champion worth six of Malgrath's hearts.

- **Eleven defenders**, each upgraded twice: seven for the main roster and four specialists, the Runeforge, the Hookmaster, the Sappers and the Hex Witch, one of each per defense
- **A lair to walk**: the Rotunda, the Rift, the Long Halls and the Sunken Garden, then Malgrath's own Heart, then the Unmapped Depths, whose roads are new every time you go in
- **Grak's journal**, filling up as you play with drawings and small stories: the spare chair, the cracked pot nobody will throw away, the squire who asked if he was going to be eaten
- **Three renowns**, easy, normal and hard, each with its own campaign, and relics for a defense where nobody got through
- **Quick Play** for any map or a maze from a seed, with every defender ready and high scores to beat

The first two defenses teach the whole roster, one recruit at a time, with the clock stopped while you think.

## Controls

- **Arrow keys** or **WASD**: move; the mouse works too
- **1** to **7**, then **Enter** or a click: choose a defender and place it
- **[** and **]**: switch between the main roster and the specialists
- **Tab**: go to the next defender you've placed
- **u** and **x**: upgrade, sell
- **t**: aim at the first, the strongest or the closest
- **r**: turn a Runeforge
- **n**: send the next wave early, for extra gold
- **p** and **f**: pause; speed 1x, 2x, 4x
- **j**: the journal, in the lair or while paused
- **h**: help; **Esc**: back; **q**: quit

Green dots are sites you can afford, amber dots sites you can't yet. What you've held, found and scored is saved by itself; a defense you leave halfway starts over.

## Options

- `termtd play -level garden -diff hard`: straight into one map (`termtd maps` lists them)
- `termtd play -maze 7`: a maze from a seed
- `termtd tutorial -stage 2`: the lesson about the specialists again
- `termtd intro`: the opening film

## History

Ben Chapman started termtd on September 18, 2026, and had an engine, maps and a working balance that same evening. He took his pacing from Bloons Tower Defense 3, studying how its rounds introduce each new threat almost alone before mixing it into the crowd, and mapped those beats onto his own twenty waves. The story came next: towers became Grak's kin, the enemies became the guild, and the exit became a dragon with opinions about money. Version 1.0 was out two weeks after the first commit. It is written in Go with nothing but the standard library.

## Credits

- termtd: Ben Chapman (0xbenc) of Kairuku Studios, with help from basedvik and DEM, on [GitHub](https://github.com/0xbenc/termtd) and [itch.io](https://tty-games.itch.io/termtd)
- License: MIT
