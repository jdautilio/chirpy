docker run -d \
  --name chippy \
  -e POSTGRES_PASSWORD=password \
  -e POSTGRES_USER=postgres \
  -v pg15_data:/var/lib/postgresql/data \
  -v "$(pwd)":/chippy \
  -w /chippy \
  chippy
