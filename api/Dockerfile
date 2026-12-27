FROM golang:1.27-alpine AS build
WORKDIR /src
# copia primeiro só as dependências para o Docker reaproveitar o cache.
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN go mod tidy && CGO_ENABLED=0 go build -ldflags="-s -w" -o /api ./cmd/api

# imagem final sem shell e sem compilador, rodando sem root
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /api /api
EXPOSE 8080
ENTRYPOINT ["/api"]
