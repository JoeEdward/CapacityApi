# Capacity App Backend

# Contents:
- [Stack](#stack)
- [Description](#description)
- [Setup](#setup)
- [To-Do](#todo)

## Stack

- GoLang
- Redis
- MySQL (MariaDB)

## Description

A backend server to handle communication for a capacity monitoring system simmilar to how google shows how busy a business is at one time.

Will be built to go along with:

- React Native Appliation to run on phones for people on doors
- React SPA for people to check the current capacity of venues
- This system to manage the communication between the two and handle configuration

## Setup

Curently everything needs to be run locally for development.

Use the included makefile to build and run the go server

This will connect to the DB as stated in the .env file

Redis can either be run locally or can be run via the docker compose file in project root

## TODO

- Move server to docker
- Update Token middleware to support new APITokens
- Add routes to update capacity on a venue

### Dependencies

- [github.com/go-sql-driver/mysql](https://github.com/go-sql-driver/mysql)
- [github.com/gorilla/mux](https://github.com/gorilla/mux)
- [github.com/joho/godotenv](https://github.com/joho/godotenv)
- [entgo.io/ent](https://entgo.io/ent)

