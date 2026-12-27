from golang:1.26.0 as builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . . 
RUN echo "building version: $APP_VERSION"
RUN cd /app/internals/cmd && go build -o /app/server
CMD ["./server"]