# godb

A relational database engine built from scratch in Go — no external DB libraries.

## Features
- Custom page-based storage engine (4KB pages)
- B+ tree indexing with insert, search, split, and delete
- Write-ahead log (WAL) for crash recovery
- Multi-table support
- Custom SQL lexer + parser (`INSERT`, `SELECT`, `DELETE`, `WHERE` with `AND`/comparisons)
- Query executor connecting parsed SQL to disk storage
- Transactions with commit/rollback
- Interactive CLI

## Usage
```bash
go build -o godb.exe .
./godb.exe
```

```sql
INSERT INTO users (name, age) VALUES ('bob', 25)
SELECT * FROM users WHERE age > 20
DELETE FROM users WHERE name = 'bob'
```

## Architecture
- `storage/` — pager, B+ tree, WAL, multi-table database
- `sql/` — lexer, parser, AST
- `engine/` — query executor, transactions
- `main.go` — CLI

Built as a from-scratch implementation of the core mechanics behind SQLite/Postgres: disk-based indexing, crash safety, SQL parsing, and atomic transactions.
