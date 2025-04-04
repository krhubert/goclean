# Goclean

A template project for Go applications with a focus on clean code and monorepo structure.

## Local environment

### Tools

List of all tools used in this project. See makes/install.mk

- [git](https://git-scm.com/downloadshttps://docs.github.com/en/repositories/working-with-files/managing-large-files/installing-git-large-file-storage)
- [go >=1.25](https://go.dev/doc/install)
- [mise](https://mise.jdx.dev/)
- [docker](https://docs.docker.com/get-docker/)

### Setup

Make sure all tools are installed.  You can verify it by running:

If all tools are present, you can initialize the project by running:

```bash
make init
```

### Development

To start the development environment, you can use:

```bash
make compose/up
```

You can see which ports are exposed by running:

```bash
make compose/ports
```

The setup uses docker compose to start all the necessary services like postgres, terrafom,
telemetry, etc. So you can start developing right away.

If you need hot-reload for your Go application, you can use `air` tool that is pre-installed.

You are ready to start developing.

Explore more commands in the Makefile, for example:

```bash
make test
make lint
make fix
```

### Help

You can get a list of all available commands and helpers by running:

```bash
make help
```
