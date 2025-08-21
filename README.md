# Cinema Management API using Golang, Gin, and Postgre

# Run migrations:

Go install [golang-migrate CLI](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate) on your machine.

Then, run (configure with your db credentials):

```sh
migrate -database "postgres://postgres:postgres@localhost:5432/bioskop_db?sslmode=disable" -path database/migrations up
```

# Run the project:

```sh
go run main.go
```

Then check on [port 9000](http://localhost:9000)

# Endpoint list:

### 1. POST /bioskop

This req will create a cinema

```json
// json req body
{
  "nama": "Sinema 456",
  "lokasi": "Kulon Gopro",
  "rating": 9.99
}
```

### 2. GET /bioskop
This req will retrieve all cinemas


### 3. GET /bioskop/:id
This req will retrieve a cinema with the provided ID


### 4. PUT /bioskop/:id
This req will update a cinema with the provided ID

```json
// json req body
{
  "nama": "Sinema 456 (updated)",
  "lokasi": "Sleman",
  "rating": 6.8
}
```

### 5. DELETE /bioskop/:id
This req will delete  a cinema with the provided ID