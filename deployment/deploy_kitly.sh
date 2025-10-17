#!/bin/bash

KITLY_STACK="kitly"
yaml_file="./kitly/kitly-app-stack.yml"

echo "Deploying Kitly application (Frontend & Backend)..."
docker stack deploy -c $yaml_file $KITLY_STACK

sleep 5
docker service ls | grep $KITLY_STACK
