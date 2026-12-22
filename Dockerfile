FROM node:24-alpine AS web
WORKDIR /src
COPY frontend/package*.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/ .
RUN npm run build

FROM golang:1.26-alpine AS api
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY migrations/ migrations/
RUN CGO_ENABLED=0 go build -trimpath -o /bin/expim ./cmd/api

FROM alpine:3.23
WORKDIR /app
COPY --from=api /bin/expim /app/expim
COPY --from=web /src/dist /app/frontend/dist
USER 65532:65532
EXPOSE 8080
CMD ["/app/expim"]
