---
title: Installation
description: Installation instructions for bitmagnet
parent: Setup
layout: default
nav_order: 1
---

# Installation

## Docker

The quickest way to get up-and-running with **bitmagnet** is with [Docker Compose](https://docs.docker.com/compose/). The following `docker-compose.yml` is a minimal example. For a more full-featured example including VPN routing and observability services see the [docker compose configuration in the GitHub repository](https://github.com/bitmagnet-io/bitmagnet/blob/main/docker-compose.yml).

```yml
services:
  bitmagnet:
    image: ghcr.io/bitmagnet-io/bitmagnet:latest
    container_name: bitmagnet
    ports:
      # API and WebUI port:
      - "3333:3333"
      # BitTorrent ports:
      - "3334:3334/tcp"
      - "3334:3334/udp"
    restart: unless-stopped
    environment:
      - MYSQL_HOST=mysql
      - MYSQL_PORT=3306
      - MYSQL_USER=bitmagnet
      - MYSQL_PASSWORD=bitmagnet
      - MYSQL_NAME=bitmagnet
    #      - TMDB_API_KEY=your_api_key
    volumes:
      - ./config:/root/.config/bitmagnet
    command:
      - worker
      - run
      - --keys=http_server
      - --keys=queue_server
      # disable the next line to run without DHT crawler
      - --keys=dht_crawler
    depends_on:
      mysql:
        condition: service_healthy

  mysql:
    image: mysql:8.0
    container_name: bitmagnet-mysql
    volumes:
      - mysql-data:/var/lib/mysql
    #    ports:
    #      - "3306:3306" Expose this port if you'd like to dig around in the database
    restart: unless-stopped
    environment:
      - MYSQL_ROOT_PASSWORD=root
      - MYSQL_DATABASE=bitmagnet
      - MYSQL_USER=bitmagnet
      - MYSQL_PASSWORD=bitmagnet
    # These options are required by bitmagnet's full-text search layer:
    # - innodb-ft-min-token-size=1 so that single-character CJK tokens are indexed
    # - innodb-ft-enable-stopword=0 so that words like "the"/"in" remain searchable
    command:
      - --character-set-server=utf8mb4
      - --collation-server=utf8mb4_unicode_ci
      - --innodb-ft-min-token-size=1
      - --innodb-ft-enable-stopword=0
      - --innodb-ft-max-token-size=84
      - --default-authentication-plugin=mysql_native_password
    healthcheck:
      test:
        - CMD-SHELL
        - mysqladmin ping -h 127.0.0.1 -u root -proot
      start_period: 20s
      interval: 10s

volumes:
  mysql-data:
```

After running `docker compose up -d` you should be able to access the web interface at `http://localhost:3333`. The DHT crawler should have started and you should see items appear in the web UI within around a minute.

To upgrade your installation you can run:

```sh
docker compose down bitmagnet
docker pull ghcr.io/bitmagnet-io/bitmagnet:latest
docker compose up -d bitmagnet
```

## go install

You can also install **bitmagnet** natively with `go install github.com/bitmagnet-io/bitmagnet`. If you choose this method you will need to [configure]({% link setup/configuration.md %}) (at a minimum) a MySQL 8.0+ instance for bitmagnet to connect to.

{: .note }
**bitmagnet** requires **MySQL 8.0 or newer**. The database server must be started with `innodb_ft_min_token_size=1` and `innodb_ft_enable_stopword=0` for [text search]({% link guides/text-search.md %}) to work correctly; see [the text search guide]({% link guides/text-search.md %}) for details.

## Running the CLI

The **bitmagnet** CLI is the entrypoint into the application. Take note of the command needed to run the CLI, depending on your installation method.

- If you are using the docker-compose example above, you can run the CLI (while the stack is started) with `docker exec -it bitmagnet bitmagnet`.
- If you installed bitmagnet with `go install`, you can run the CLI with `bitmagnet`.

When referring to CLI commands in the rest of the documentation, for simplicity we will use `bitmagnet`; please substitute this for the correct command. For example, to show the CLI help, run:

```sh
bitmagnet --help
```

## Starting **bitmagnet**

**bitmagnet** runs as multiple worker processes that can be started either individually or all at once. To start all workers, run:

```sh
bitmagnet worker run --all
```

Alternatively, specify individual workers to start:

```sh
bitmagnet worker run --keys=http_server,queue_server,dht_crawler
```
