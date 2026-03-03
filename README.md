
Build

```bash
go build -o myscript main.go
```

Run

```bash
./myscript import \
  --source-uri mongodb+srv://user:pass@cluster.mongodb.net \
  --source-db cicvdb \
  --dest-uri mongodb://localhost:27017 \
  --dest-db localcopy
```
