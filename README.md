# Go Todo

![hero](https://res.cloudinary.com/ichtrojan/image/upload/v1574958373/Screenshot_2019-11-28_at_17.22.25_gyegdr.png)

## Introduction

A simple todolist application written in Go 

## Requirements
* Go installed, version 1.26 or newer

## Installation

* Clone this repo 

```bash
git clone https://github.com/ichtrojan/go-todo.git
```

* Change Directory

```bash
cd go-todo
```

* Initiate `.env` file

```bash
cp .env.example .env
```

* Modify the `.env` file if you want other values. Both are required:
  * `PORT` is the port the application listens on
  * `DB_PATH` is the SQLite database file that holds your todos, relative to the directory you run the application from. The file is created on the first run; its folder must exist

## Usage

To run this application, execute:

```bash
go run main.go
```

You should be able to access this application at `http://127.0.0.1:4040`

>**NOTE**<br>
>If you modified the port in the `.env` file, you should access the application for the port you set

The History link on the todo page opens `/history`, which lists what was added, completed and deleted today and on the six days before, newest first. Older entries stay in the database but are not shown.

## Conclusion 

This Project is an example to teach CRUD using the default `database/sql` package and how to serve html templates properly.

If you have anything to add to this, please send in a PR as it will no longer be actively maintained by [me](https://github.com/ichtrojan).
