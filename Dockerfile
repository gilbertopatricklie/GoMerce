FROM golang:1.27.4

WORKDIR /app

#copy gomod and gosum first, so if the source code change and dependency dont, this is still cached
#btw ./ means current/working directory
COPY go.mod go.sum ./

RUN go mod download

COPY . /app

RUN go build -o gomerce .

EXPOSE 8080

CMD ["./gomerce"]