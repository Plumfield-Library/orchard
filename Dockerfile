# Stage 1: build (match the version to your go.mod)
FROM golang:1.27-alpine AS build
WORKDIR /src

# Toolchain: cached
RUN apk add --no-cache nodejs npm
RUN npm install -g pnpm@10
ENV CI=true

# Go deps: cached
COPY go.mod go.sum ./
RUN go mod download

# All the code: not cached
COPY . .

# Install frontend deps
RUN cd frontend && pnpm install --frozen-lockfile
# Install admin deps
RUN cd admin && pnpm install --frozen-lockfile
# Generate the vite builds
RUN go generate ./...
# Build
RUN CGO_ENABLED=0 go build -o /orchard .

# Stage 2: run
FROM gcr.io/distroless/static-debian13
WORKDIR /app
COPY --from=build /orchard ./orchard
COPY config.json ./config.json
EXPOSE 8080
ENTRYPOINT ["./orchard"]
