FROM postgres:15

# Install Go
RUN apt-get update && apt-get install -y curl && \
    curl -sS https://webi.sh/golang | sh && \
    apt-get clean && rm -rf /var/lib/apt/lists/*

# Add Go to PATH
ENV PATH="/root/.local/opt/go/bin:/root/go/bin:$PATH"



# Install Boot.dev CLI
RUN go install github.com/bootdotdev/bootdev@latest
RUN go install github.com/pressly/goose/v3/cmd/goose@latest
RUN go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
