#!/bin/bash

MONGODB_STACK="mongodb"
yaml_file="./mongodb/mongodb-stack.yml"

echo "Deploying MongoDB..."
docker stack deploy -c $yaml_file $MONGODB_STACK

sleep 5
docker service ls | grep $MONGODB_STACK
