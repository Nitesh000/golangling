# dockerfile1: A container of 10 MB
#
# This image has 1.2 GB: the compiler, a complete Linux and the source code. It
# downloads all packages again after each change, runs as root, and contains a
# password that everybody with the image can read.
#
# Go can do better. One program without dependencies is all you need, and nothing
# in the image that an attacker could use.
#
# YOUR TASK: write a Dockerfile with two stages. The program is built from
# ./cmd/shop. The tests check the file, you don't need Docker. If you have it,
# try your version with a program of your own.
#
# Check it:  go run . check dockerfile1
# Stuck?     go run . hint dockerfile1

FROM golang:latest
WORKDIR /src
COPY . .
ENV DB_PASSWORD=carrot123
RUN go build -o /app ./cmd/shop
ENTRYPOINT /app
