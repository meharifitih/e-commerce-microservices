FROM golang:1.24-alpine AS build
RUN apk --no-cache add gcc g++ make ca-certificates
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY pkg pkg
RUN CGO_ENABLED=1 go build -o /app/product ./product/cmd/product

FROM alpine:3.19
RUN apk --no-cache add ca-certificates netcat-openbsd
WORKDIR /app
COPY --from=build /app/product .
EXPOSE 8080
CMD ["./product"]