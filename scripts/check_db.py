import os
import sqlite3

path = os.path.expandvars(r"%APPDATA%/AIDomainMiner/data/domains.db")
conn = sqlite3.connect(path)
print("tables", conn.execute("select name from sqlite_master where type='table'").fetchall())
print("summary", conn.execute("select count(*), sum(score is not null), sum(score is null), round(avg(score),2) from domains").fetchone())
print("status", conn.execute("select status,count(*) from domains group by status").fetchall())
print("high", conn.execute("select count(*) from domains where score >= 7").fetchone())
print("recent", conn.execute("select domain,status,score,scored_at from domains where score is not null order by scored_at desc limit 10").fetchall())
conn.close()
