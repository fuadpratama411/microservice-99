# Microservices Project

This project consists of three microservices:

1.  `public-service`: A public API gateway written in Go.
2.  `user-service`: A service for managing user data, written in Go.
3.  `listing-service`: A service for managing listings, written in Python.

## How to Run

This project comes with a `Makefile` to easily manage all services.

### Prerequisites

Make sure you have installed:
-   Go
-   Python 3.11
-   `make`

### Running All Services

To run all services concurrently in the background, use the command:

```bash
make
```

or

```bash
make start
```

### Stopping All Services

To stop all running services, use the command:

```bash
make stop
```