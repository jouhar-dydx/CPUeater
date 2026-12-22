# Step 1: build the program in an image that has Go.
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod *.go ./
RUN CGO_ENABLED=0 go build -o /CPUeater .

# Step 2: copy only the program into an empty image.
FROM scratch
COPY --from=build /CPUeater /CPUeater
ENTRYPOINT ["/CPUeater"]