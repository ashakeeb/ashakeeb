#!/bin/bash

source lib/greeter.sh

echo "What's your name"
read my_name

Greeter "$my_name"
