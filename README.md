<p align="start">
  <img src="./assets/dragondb-logo.png" alt="DragonDB logo" width="80" />
</p>

# DragonDB Go database
## A DB is more than just a data format

Persisting data to disk (durability) is the #1 criterion of a traditional DB.
This is why mobile phones use SQLite, a file-based DB. But why not just use files 
if the database is just a file anyway? Because “persisting” has some concrete requirements: 
At some point, the data added to the DB is guaranteed to persist even if the machine crashes 
(by power loss or whatever).


There are 2 requirements: to survive crashes; to confirm the state of durability. Considering 
that most databases run on filesystems, a filesystem must also meet these requirements.
So filesystems are somewhat similar to databases. 

However, the big difference is that typical filesystem use (writing to files) has no durability 
guarantee, resulting in data loss or corruption after a power loss, while typical database use guarantees durability.


This was a challenge that I desired to approach as an attempt to study GO in a more vertical way.
## Used material:

The GO programming language.

Hands-on Software Engineering with Go Lang.

https://build-your-own.org/database/
