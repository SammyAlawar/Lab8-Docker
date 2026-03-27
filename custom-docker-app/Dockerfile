FROM golang:1.26-alpine

# Same as running mkdir /app && cd /app 
WORKDIR /app

# go.mod is the equivalent of requirements.txt in Python, go.sum is for integrity checks
COPY ./go.mod ./go.sum . 

# This will download the dependencies specified in go.mod
RUN go mod download 

COPY src/ ./src
# Compile the Go code into a binary called "server"
RUN go build -o server ./src/main.go 

EXPOSE 3000

# Run the binary when the container starts
CMD ["./server"]