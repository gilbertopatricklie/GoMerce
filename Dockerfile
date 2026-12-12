FROM golang:1.27.4 AS builder

WORKDIR /app

#copy gomod and gosum first, so if the source code change and dependency dont, this is still cached
#btw ./ means current/working directory
COPY go.mod go.sum ./

RUN go mod download

COPY . /app

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/gomerce ./cmd/api

#MULTISTAGE STARTS HEREE

FROM alpine:3.20

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /out/gomerce ./gomerce

EXPOSE 8080

CMD ["./gomerce"]