from golang:1.24.4 as builder
WORKDIR /app
COPY go.mod ./
# RUN go mod download
COPY . . 
RUN echo "building version: $APP_VERSION"
RUN cd /app/features/cmd && go build -o /app/server
CMD ["./server"]