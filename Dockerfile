# Use an image with Go installed to build and run the server.
FROM golang:1.27.2-alpine

# Run the following commands inside /app in the container.
WORKDIR /app

# Copy the project into the container; .dockerignore excludes local files.
COPY . .

# Compile only the backend executable.
RUN go build -o stelis-server ./cmd/server

# Describe the intended server port; this does not configure or publish it.
EXPOSE 3611

# Listen on the container network so the published port can reach the server.
ENV STELIS_SERVER_HOST=0.0.0.0

# Run the backend when the container starts.
CMD ["./stelis-server"]
