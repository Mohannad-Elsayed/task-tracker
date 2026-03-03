# Task Tracker CLI

A simple command-line task management tool written in Go. Tasks are persisted locally in a `data.json` file.

---

This project is a practice implementation for [Task Tracker](https://roadmap.sh/projects/task-tracker).

---

## Requirements

- [Go](https://golang.org/dl/) 1.21 or higher

---

## Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/your-username/task-tracker.git
   cd task-tracker
   ```

2. **Build the binary**
   ```bash
   go build -o task-tracker .
   ```

3. *(Optional)* **Move it to your PATH for global access**
   ```bash
   mv task-tracker /usr/local/bin/task-tracker
   ```

---

## Usage

```bash
task-tracker <command> [arguments]
```

### Commands

#### ➕ Add a Task
```bash
task-tracker add <description>
```
Example:
```bash
task-tracker add Buy groceries
```

---

#### ✏️ Update a Task
```bash
task-tracker update <id> <new description>
```
Example:
```bash
task-tracker update 1 Buy groceries and cook dinner
```

---

#### 🗑️ Delete a Task
```bash
task-tracker delete <id>
```
Example:
```bash
task-tracker delete 1
```

---

#### 🔄 Mark a Task Status
```bash
task-tracker mark <id> <status>
```
Available statuses:
| Status       | Description          |
|--------------|----------------------|
| `InProgress` | Mark as in progress  |
| `Done`       | Mark as done         |

Example:
```bash
task-tracker mark 2 InProgress
task-tracker mark 2 Done
```

---

#### 📋 List Tasks
```bash
task-tracker list <filter>
```
Available filters:
| Filter       | Description                    |
|--------------|--------------------------------|
| `all`        | List all tasks                 |
| `done`       | List completed tasks           |
| `notdone`    | List todo and in-progress tasks|
| `inprogress` | List in-progress tasks only    |

Example:
```bash
task-tracker list all
task-tracker list done
task-tracker list notdone
task-tracker list inprogress
```

---

## Data Storage

Tasks are stored automatically in a `data.json` file in the **current working directory** where the binary is run. No external database or setup is required.

---

## Task Fields

Each task contains the following information:

| Field         | Description                        |
|---------------|------------------------------------|
| `id`          | Unique integer identifier          |
| `desc`        | Task description                   |
| `status`      | `Not Started`, `In Progress`, `Done` |
| `cat`         | Creation timestamp                 |
| `uat`         | Last updated timestamp             |

---

*This README was generated using Claude (claude-sonnet-4-6) by Anthropic.*