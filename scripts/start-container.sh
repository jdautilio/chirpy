docker run -d \
  --name chirpy \
  -e POSTGRES_PASSWORD=password \
  -e POSTGRES_USER=postgres \
  -e GOOSE_DRIVER=postgres \
  -e GOOSE_DBSTRING=postgres://postgres:password@localhost:5432/chirpy \
  -e GOOSE_MIGRATION_DIR=/chirpy/sql/schema \
  -v pg15_data:/var/lib/postgresql/data \
  -v "$(pwd)":/chirpy \
  -w /chirpy \
  chirpy
