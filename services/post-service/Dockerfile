# Build from the repo root: docker build -f services/post-service/Dockerfile .
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY services/post-service services/post-service
RUN CGO_ENABLED=0 go build -o /server ./services/post-service/cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /server /server
EXPOSE 8080
ENTRYPOINT ["/server"]
