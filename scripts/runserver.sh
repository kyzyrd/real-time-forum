#!/bin/bash

container_name="real-time-forum"
image_name="real-time-forum-image"

GREEN="\033[1;38;2;0;255;0m"
ORANGE="\033[1;38;2;255;128;0m"

print_log(){
    color1=$1
    text=$2
    color2=$3
    what=$4
    printf "$1$2\033[m $3$4\033[m\n"
}

# Get the directory where the script is located
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
# Project root is one level up
PROJECT_ROOT="$( cd "$SCRIPT_DIR/.." && pwd )"

if [ -z "$1" ]; then
  echo "Usage: ./scripts/runserver.sh <ip:port>"
  exit 1
fi

printf "\n"
docker rmi $image_name 2>/dev/null || true; print_log $GREEN "cleared image" $ORANGE $image_name
docker build -t $image_name "$PROJECT_ROOT"; print_log $GREEN "image created" $ORANGE $image_name

docker ps -a --filter "ancestor=$image_name" -q | xargs -r docker rm; print_log $GREEN "container cleared" $ORANGE $container_name

print_log $GREEN "running" $ORANGE $container_name
docker run --rm -it \
  -p $1:8443 \
  -v "$PROJECT_ROOT/.env":/real-time-forum/.env \
  -v "$PROJECT_ROOT/certs":/real-time-forum/certs \
  --name $container_name $image_name
docker rmi $image_name
print_log $GREEN "complete"
