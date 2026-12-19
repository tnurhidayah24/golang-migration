FROM golang:1.20-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/golang-migration .

FROM alpine:3.20
WORKDIR /app
COPY --from=build /out/golang-migration ./golang-migration
EXPOSE 8000
CMD ["./golang-migration"]
