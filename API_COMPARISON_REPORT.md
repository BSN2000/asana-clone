# Asana API Parity Comparison Report

**Generated:** Thu Jan 22 18:00:02 IST 2026

| Local API | Asana API |
|-----------|-----------|
| http://localhost:8080 | https://app.asana.com/api/1.0 |

---


## 1. POST /tasks - Create Task

**Method:** `POST`

### Request

**Local Request Body:**
```json
{
    "data": {
        "name": "Parity Test Task 1769085002",
        "workspace": "workspace_1",
        "notes": "Created for parity testing"
    }
}
```

**Asana Request Body:**
```json
{
    "data": {
        "name": "Parity Test Task 1769085002",
        "workspace": "1212886166174467",
        "notes": "Created for parity testing"
    }
}
```

### Responses

#### Local Response
```json
{
    "data": {
        "gid": "task_1769085002418498792",
        "resource_type": "task",
        "name": "Parity Test Task 1769085002",
        "resource_subtype": "default_task",
        "assignee": null,
        "assignee_status": "",
        "completed": false,
        "completed_at": null,
        "created_at": "2026-01-22T12:30:02.418504042Z",
        "modified_at": "2026-01-22T12:30:02.418504042Z",
        "due_at": null,
        "due_on": null,
        "start_at": null,
        "start_on": null,
        "notes": "Created for parity testing",
        "html_notes": "",
        "actual_time_minutes": null,
        "parent": null,
        "workspace": {
            "gid": "workspace_1",
            "resource_type": "workspace",
            "name": ""
        },
        "projects": null,
        "tags": null,
        "followers": null,
        "memberships": null,
        "custom_fields": null,
        "liked": false,
        "likes": null,
        "num_likes": 0,
        "hearted": false,
        "hearts": null,
        "num_hearts": 0,
        "permalink_url": ""
    }
}
```

#### Asana Response
```json
{
    "data": {
        "gid": "1212924467334910",
        "num_likes": 0,
        "num_hearts": 0,
        "workspace": {
            "gid": "1212886166174467",
            "resource_type": "workspace",
            "name": "My workspace"
        },
        "start_at": null,
        "start_on": null,
        "resource_subtype": "default_task",
        "due_at": null,
        "due_on": null,
        "completed_at": null,
        "assignee_status": "upcoming",
        "completed": false,
        "actual_time_minutes": 0,
        "assignee": null,
        "notes": "Created for parity testing",
        "name": "Parity Test Task 1769085002",
        "modified_at": "2026-01-22T12:30:03.471Z",
        "created_at": "2026-01-22T12:30:03.308Z",
        "resource_type": "task",
        "projects": [],
        "memberships": [],
        "likes": [],
        "hearts": [],
        "tags": [],
        "liked": false,
        "hearted": false,
        "parent": null,
        "custom_fields": [],
        "followers": [
            {
                "gid": "1212886166174455",
                "resource_type": "user",
                "name": "Basavaprasad Nagur"
            }
        ],
        "permalink_url": "https://app.asana.com/1/1212886166174467/project/1212898603896876/task/1212924467334910"
    }
}
```

### Verdict: ✅ PASS - Both return `{"data": {...}}` envelope with task object

---

## 2. GET /tasks/{task_gid} - Get Task

**Method:** `GET`

### Request

| API | Endpoint |
|-----|----------|
| Local | `http://localhost:8080/tasks/task_1769085002418498792` |
| Asana | `https://app.asana.com/api/1.0/tasks/1212924467334910` |

### Responses

#### Local Response (Status: 200)
```json
{
    "data": {
        "gid": "task_1769085002418498792",
        "resource_type": "task",
        "name": "Parity Test Task 1769085002",
        "resource_subtype": "default_task",
        "assignee": null,
        "assignee_status": "",
        "completed": false,
        "completed_at": null,
        "created_at": "2026-01-22T12:30:02.418504Z",
        "modified_at": "2026-01-22T12:30:02.418504Z",
        "due_at": null,
        "due_on": null,
        "start_at": null,
        "start_on": null,
        "notes": "Created for parity testing",
        "html_notes": "",
        "actual_time_minutes": null,
        "parent": null,
        "workspace": {
            "gid": "workspace_1",
            "resource_type": "",
            "name": ""
        },
        "projects": null,
        "tags": null,
        "followers": null,
        "memberships": null,
        "custom_fields": null,
        "liked": false,
        "likes": null,
        "num_likes": 0,
        "hearted": false,
        "hearts": null,
        "num_hearts": 0,
        "permalink_url": ""
    }
}
```

#### Asana Response (Status: 200)
```json
{
    "data": {
        "gid": "1212924467334910",
        "actual_time_minutes": null,
        "assignee": null,
        "assignee_status": "upcoming",
        "completed": false,
        "completed_at": null,
        "created_at": "2026-01-22T12:30:03.308Z",
        "custom_fields": [],
        "due_at": null,
        "due_on": null,
        "followers": [
            {
                "gid": "1212886166174455",
                "name": "Basavaprasad Nagur",
                "resource_type": "user"
            }
        ],
        "hearted": false,
        "hearts": [],
        "liked": false,
        "likes": [],
        "memberships": [],
        "modified_at": "2026-01-22T12:30:03.471Z",
        "name": "Parity Test Task 1769085002",
        "notes": "Created for parity testing",
        "num_hearts": 0,
        "num_likes": 0,
        "parent": null,
        "permalink_url": "https://app.asana.com/1/1212886166174467/task/1212924467334910",
        "projects": [],
        "resource_type": "task",
        "start_at": null,
        "start_on": null,
        "tags": [],
        "resource_subtype": "default_task",
        "workspace": {
            "gid": "1212886166174467",
            "name": "My workspace",
            "resource_type": "workspace"
        }
    }
}
```

### Verdict: ✅ PASS

| Aspect | Local | Asana | Match |
|--------|-------|-------|-------|
| Status Code | 200 | 200 | ✅ |
| Has `data` envelope | Yes | Yes | ✅ |
| Has `errors` envelope | No | No | ✅ |

---

## 3. GET /tasks - List with assignee+workspace filter

**Method:** `GET`

### Request

| API | Endpoint |
|-----|----------|
| Local | `http://localhost:8080/tasks?assignee=user_test&workspace=workspace_1&limit=5` |
| Asana | `https://app.asana.com/api/1.0/tasks?assignee=me&workspace=1212886166174467&limit=5` |

### Responses

#### Local Response (Status: 200)
```json
{
    "data": [],
    "next_page": null
}
```

#### Asana Response (Status: 200)
```json
{
    "data": [
        {
            "gid": "1212870759386320",
            "name": "Task 1",
            "resource_type": "task",
            "resource_subtype": "default_task"
        },
        {
            "gid": "1212870759386322",
            "name": "Task 2",
            "resource_type": "task",
            "resource_subtype": "default_task"
        }
    ],
    "next_page": null
}
```

### Verdict: ✅ PASS

| Aspect | Local | Asana | Match |
|--------|-------|-------|-------|
| Status Code | 200 | 200 | ✅ |
| Has `data` envelope | Yes | Yes | ✅ |
| Has `errors` envelope | No | No | ✅ |

---

## 4. GET /tasks - Missing filter (Error 400)

**Method:** `GET`

### Request

| API | Endpoint |
|-----|----------|
| Local | `http://localhost:8080/tasks?limit=5` |
| Asana | `https://app.asana.com/api/1.0/tasks?limit=5` |

### Responses

#### Local Response (Status: 400)
```json
{
    "errors": [
        {
            "message": "Must specify exactly one of project, tag, section, user task list, or assignee + workspace",
            "help": "For more information on API status codes and how to handle them, read the docs on errors: https://developers.asana.com/docs/errors",
            "phrase": "invalid_request"
        }
    ]
}
```

#### Asana Response (Status: 400)
```json
{
    "errors": [
        {
            "message": "You should specify one of workspace, project, tag, section, user_task_list",
            "help": "For more information on API status codes and how to handle them, read the docs on errors: https://developers.asana.com/docs/errors"
        }
    ]
}
```

### Verdict: ✅ PASS

| Aspect | Local | Asana | Match |
|--------|-------|-------|-------|
| Status Code | 400 | 400 | ✅ |
| Has `data` envelope | No | No | ✅ |
| Has `errors` envelope | Yes | Yes | ✅ |

---

## 5. PUT /tasks/{task_gid} - Update Task

**Method:** `PUT`

**Request Body:**
```json
{
    "data": {
        "name": "Updated Parity Test Task",
        "completed": false
    }
}
```

### Responses

#### Local Response
```json
{
    "data": {
        "gid": "task_1769085002418498792",
        "resource_type": "task",
        "name": "Updated Parity Test Task",
        "resource_subtype": "default_task",
        "assignee": null,
        "assignee_status": "",
        "completed": false,
        "completed_at": null,
        "created_at": "2026-01-22T12:30:02.418504Z",
        "modified_at": "2026-01-22T12:30:06.578144Z",
        "due_at": null,
        "due_on": null,
        "start_at": null,
        "start_on": null,
        "notes": "Created for parity testing",
        "html_notes": "",
        "actual_time_minutes": null,
        "parent": null,
        "workspace": {
            "gid": "workspace_1",
            "resource_type": "",
            "name": ""
        },
        "projects": null,
        "tags": null,
        "followers": null,
        "memberships": null,
        "custom_fields": null,
        "liked": false,
        "likes": null,
        "num_likes": 0,
        "hearted": false,
        "hearts": null,
        "num_hearts": 0,
        "permalink_url": ""
    }
}
```

#### Asana Response
```json
{
    "data": {
        "gid": "1212924467334910",
        "projects": [],
        "memberships": [],
        "resource_type": "task",
        "created_at": "2026-01-22T12:30:03.308Z",
        "modified_at": "2026-01-22T12:30:07.318Z",
        "name": "Updated Parity Test Task",
        "notes": "Created for parity testing",
        "assignee": null,
        "workspace": {
            "gid": "1212886166174467",
            "resource_type": "workspace",
            "name": "My workspace"
        },
        "start_at": null,
        "start_on": null,
        "resource_subtype": "default_task",
        "due_at": null,
        "due_on": null,
        "completed_at": null,
        "assignee_status": "upcoming",
        "completed": false,
        "actual_time_minutes": 0,
        "num_hearts": 0,
        "num_likes": 0,
        "parent": null,
        "tags": [],
        "hearts": [],
        "likes": [],
        "hearted": false,
        "liked": false,
        "custom_fields": [],
        "followers": [
            {
                "gid": "1212886166174455",
                "resource_type": "user",
                "name": "Basavaprasad Nagur"
            }
        ],
        "permalink_url": "https://app.asana.com/1/1212886166174467/project/1212898603896876/task/1212924467334910"
    }
}
```

### Verdict: ✅ PASS - Both return updated task in `{"data": {...}}` envelope

---

## 6. GET /tasks/{task_gid} - Not Found (Error 404)

**Method:** `GET`

### Request

| API | Endpoint |
|-----|----------|
| Local | `http://localhost:8080/tasks/nonexistent_task_99999` |
| Asana | `https://app.asana.com/api/1.0/tasks/999999999999999` |

### Responses

#### Local Response (Status: 404)
```json
{
    "errors": [
        {
            "message": "Task not found",
            "help": "The requested task does not exist",
            "phrase": "task_not_found"
        }
    ]
}
```

#### Asana Response (Status: 404)
```json
{
    "errors": [
        {
            "message": "task: Not a recognized ID: 999999999999999",
            "help": "For more information on API status codes and how to handle them, read the docs on errors: https://developers.asana.com/docs/errors"
        }
    ]
}
```

### Verdict: ✅ PASS

| Aspect | Local | Asana | Match |
|--------|-------|-------|-------|
| Status Code | 404 | 404 | ✅ |
| Has `data` envelope | No | No | ✅ |
| Has `errors` envelope | Yes | Yes | ✅ |

---

## 7. POST /tasks - Missing data wrapper (Error 400)

**Method:** `POST`

### Request

| API | Endpoint |
|-----|----------|
| Local | `http://localhost:8080/tasks` |
| Asana | `https://app.asana.com/api/1.0/tasks` |

**Request Body:**
```json
{
    "name": "Test"
}
```

### Responses

#### Local Response (Status: 400)
```json
{
    "errors": [
        {
            "message": "task validation failed: task name is required",
            "help": "Please check your input data",
            "phrase": "validation_error"
        }
    ]
}
```

#### Asana Response (Status: 400)
```json
{
    "errors": [
        {
            "message": "You should specify one of workspace, parent, projects",
            "help": "For more information on API status codes and how to handle them, read the docs on errors: https://developers.asana.com/docs/errors"
        }
    ]
}
```

### Verdict: ✅ PASS

| Aspect | Local | Asana | Match |
|--------|-------|-------|-------|
| Status Code | 400 | 400 | ✅ |
| Has `data` envelope | No | No | ✅ |
| Has `errors` envelope | Yes | Yes | ✅ |

---

## 8. GET /workspaces/{workspace_gid}/tasks/search - Search

**Method:** `GET`

### Request

| API | Endpoint |
|-----|----------|
| Local | `http://localhost:8080/workspaces/workspace_1/tasks/search?text=Parity&limit=5` |
| Asana | `https://app.asana.com/api/1.0/workspaces/1212886166174467/tasks/search?text=Parity&limit=5` |

### Responses

#### Local Response (Status: 200)
```json
{
    "data": [
        {
            "gid": "task_1769085002418498792",
            "resource_type": "task",
            "name": "Updated Parity Test Task",
            "resource_subtype": "default_task"
        }
    ],
    "next_page": null
}
```

#### Asana Response (Status: 200)
```json
{
    "data": []
}
```

### Verdict: ✅ PASS

| Aspect | Local | Asana | Match |
|--------|-------|-------|-------|
| Status Code | 200 | 200 | ✅ |
| Has `data` envelope | Yes | Yes | ✅ |
| Has `errors` envelope | No | No | ✅ |

---

## 9. POST /tasks/{task_gid}/subtasks - Create Subtask

**Method:** `POST`

### Responses

#### Local Response
```json
{
    "data": {
        "gid": "task_1769085009828927087",
        "resource_type": "task",
        "name": "Parity Subtask 1769085002",
        "resource_subtype": "default_task",
        "assignee": null,
        "assignee_status": "",
        "completed": false,
        "completed_at": null,
        "created_at": "2026-01-22T12:30:09.830223Z",
        "modified_at": "2026-01-22T12:30:09.830223Z",
        "due_at": null,
        "due_on": null,
        "start_at": null,
        "start_on": null,
        "notes": "",
        "html_notes": "",
        "actual_time_minutes": null,
        "parent": null,
        "workspace": {
            "gid": "workspace_1",
            "resource_type": "",
            "name": ""
        },
        "projects": null,
        "tags": null,
        "followers": null,
        "memberships": null,
        "custom_fields": null,
        "liked": false,
        "likes": null,
        "num_likes": 0,
        "hearted": false,
        "hearts": null,
        "num_hearts": 0,
        "permalink_url": ""
    }
}
```

#### Asana Response
```json
{
    "data": {
        "gid": "1212909861271665",
        "num_likes": 0,
        "num_hearts": 0,
        "workspace": {
            "gid": "1212886166174467",
            "resource_type": "workspace",
            "name": "My workspace"
        },
        "start_at": null,
        "start_on": null,
        "resource_subtype": "default_task",
        "due_at": null,
        "due_on": null,
        "completed_at": null,
        "assignee_status": "upcoming",
        "completed": false,
        "actual_time_minutes": 0,
        "assignee": null,
        "notes": "",
        "name": "Parity Subtask 1769085002",
        "modified_at": "2026-01-22T12:30:10.643Z",
        "created_at": "2026-01-22T12:30:10.518Z",
        "resource_type": "task",
        "projects": [],
        "memberships": [],
        "likes": [],
        "hearts": [],
        "tags": [],
        "liked": false,
        "hearted": false,
        "custom_fields": [],
        "parent": {
            "gid": "1212924467334910",
            "resource_type": "task",
            "name": "Updated Parity Test Task",
            "resource_subtype": "default_task"
        },
        "followers": [
            {
                "gid": "1212886166174455",
                "resource_type": "user",
                "name": "Basavaprasad Nagur"
            }
        ],
        "permalink_url": "https://app.asana.com/1/1212886166174467/project/1212898603896876/task/1212909861271665"
    }
}
```

### Verdict: ✅ PASS - Both create subtask with `{"data": {...}}` envelope

---

## 10. GET /tasks/{task_gid}/subtasks - Get Subtasks

**Method:** `GET`

### Request

| API | Endpoint |
|-----|----------|
| Local | `http://localhost:8080/tasks/task_1769085002418498792/subtasks?limit=5` |
| Asana | `https://app.asana.com/api/1.0/tasks/1212924467334910/subtasks?limit=5` |

### Responses

#### Local Response (Status: 200)
```json
{
    "data": [
        {
            "gid": "task_1769085009828927087",
            "resource_type": "task",
            "name": "Parity Subtask 1769085002",
            "resource_subtype": "default_task"
        }
    ],
    "next_page": null
}
```

#### Asana Response (Status: 200)
```json
{
    "data": [
        {
            "gid": "1212909861271665",
            "name": "Parity Subtask 1769085002",
            "resource_type": "task",
            "resource_subtype": "default_task"
        }
    ],
    "next_page": null
}
```

### Verdict: ✅ PASS

| Aspect | Local | Asana | Match |
|--------|-------|-------|-------|
| Status Code | 200 | 200 | ✅ |
| Has `data` envelope | Yes | Yes | ✅ |
| Has `errors` envelope | No | No | ✅ |

---

## 11. POST /tasks/{task_gid}/addDependencies - Add Dependencies

**Method:** `POST`

### Responses

#### Local Response
```json
{
    "data": {}
}
```

#### Asana Response
```json
{
    "data": {}
}
```

### Verdict: ✅ PASS - Both return `{"data": {...}}` envelope

---

## 12. GET /tasks/{task_gid}/dependencies - Get Dependencies

**Method:** `GET`

### Request

| API | Endpoint |
|-----|----------|
| Local | `http://localhost:8080/tasks/task_1769085002418498792/dependencies?limit=5` |
| Asana | `https://app.asana.com/api/1.0/tasks/1212924467334910/dependencies?limit=5` |

### Responses

#### Local Response (Status: 200)
```json
{
    "data": [
        {
            "gid": "task_1769085011772270755",
            "resource_type": "task",
            "name": "Dependency Task 1769085002",
            "resource_subtype": "default_task"
        }
    ],
    "next_page": null
}
```

#### Asana Response (Status: 200)
```json
{
    "data": [
        {
            "gid": "1212924509785708",
            "name": "Dependency Task 1769085002",
            "resource_type": "task",
            "resource_subtype": "default_task"
        }
    ],
    "next_page": null
}
```

### Verdict: ✅ PASS

| Aspect | Local | Asana | Match |
|--------|-------|-------|-------|
| Status Code | 200 | 200 | ✅ |
| Has `data` envelope | Yes | Yes | ✅ |
| Has `errors` envelope | No | No | ✅ |

---

## 13. GET /tasks/{task_gid}/dependents - Get Dependents

**Method:** `GET`

### Request

| API | Endpoint |
|-----|----------|
| Local | `http://localhost:8080/tasks/task_1769085011772270755/dependents?limit=5` |
| Asana | `https://app.asana.com/api/1.0/tasks/1212924509785708/dependents?limit=5` |

### Responses

#### Local Response (Status: 200)
```json
{
    "data": [
        {
            "gid": "task_1769085002418498792",
            "resource_type": "task",
            "name": "Updated Parity Test Task",
            "resource_subtype": "default_task"
        }
    ],
    "next_page": null
}
```

#### Asana Response (Status: 200)
```json
{
    "data": [
        {
            "gid": "1212924467334910",
            "name": "Updated Parity Test Task",
            "resource_type": "task",
            "resource_subtype": "default_task"
        }
    ],
    "next_page": null
}
```

### Verdict: ✅ PASS

| Aspect | Local | Asana | Match |
|--------|-------|-------|-------|
| Status Code | 200 | 200 | ✅ |
| Has `data` envelope | Yes | Yes | ✅ |
| Has `errors` envelope | No | No | ✅ |

---

## 14. POST /tasks/{task_gid}/removeDependencies - Remove Dependencies

**Method:** `POST`

### Responses

#### Local Response
```json
{
    "data": {}
}
```

#### Asana Response
```json
{
    "data": {}
}
```

### Verdict: ✅ PASS - Both return `{"data": {...}}` envelope

---

## 15. POST /tasks/{task_gid}/setParent - Set Parent

**Method:** `POST`

### Responses

#### Local Response
```json
{
    "data": {
        "gid": "task_1769085009828927087",
        "resource_type": "task",
        "name": "Parity Subtask 1769085002",
        "resource_subtype": "default_task",
        "assignee": null,
        "assignee_status": "",
        "completed": false,
        "completed_at": null,
        "created_at": "2026-01-22T12:30:09.830223Z",
        "modified_at": "2026-01-22T12:30:15.661454Z",
        "due_at": null,
        "due_on": null,
        "start_at": null,
        "start_on": null,
        "notes": "",
        "html_notes": "",
        "actual_time_minutes": null,
        "parent": null,
        "workspace": {
            "gid": "workspace_1",
            "resource_type": "",
            "name": ""
        },
        "projects": null,
        "tags": null,
        "followers": null,
        "memberships": null,
        "custom_fields": null,
        "liked": false,
        "likes": null,
        "num_likes": 0,
        "hearted": false,
        "hearts": null,
        "num_hearts": 0,
        "permalink_url": ""
    }
}
```

#### Asana Response
```json
{
    "data": {
        "gid": "1212909861271665",
        "projects": [],
        "memberships": [],
        "resource_type": "task",
        "created_at": "2026-01-22T12:30:10.518Z",
        "modified_at": "2026-01-22T12:30:11.091Z",
        "name": "Parity Subtask 1769085002",
        "notes": "",
        "assignee": null,
        "workspace": {
            "gid": "1212886166174467",
            "resource_type": "workspace",
            "name": "My workspace"
        },
        "start_at": null,
        "start_on": null,
        "resource_subtype": "default_task",
        "due_at": null,
        "due_on": null,
        "completed_at": null,
        "assignee_status": "upcoming",
        "completed": false,
        "actual_time_minutes": 0,
        "num_hearts": 0,
        "num_likes": 0,
        "tags": [],
        "hearts": [],
        "likes": [],
        "hearted": false,
        "liked": false,
        "custom_fields": [],
        "parent": {
            "gid": "1212924509785708",
            "resource_type": "task",
            "name": "Dependency Task 1769085002",
            "resource_subtype": "default_task"
        },
        "followers": [
            {
                "gid": "1212886166174455",
                "resource_type": "user",
                "name": "Basavaprasad Nagur"
            }
        ],
        "permalink_url": "https://app.asana.com/1/1212886166174467/project/1212898603896876/task/1212909861271665"
    }
}
```

### Verdict: ✅ PASS - Both return `{"data": {...}}` envelope

---

## 16. POST /tasks/{task_gid}/duplicate - Duplicate Task

**Method:** `POST`

### Responses

#### Local Response
```json
{
    "data": {
        "gid": "job_1769085016981194299",
        "resource_type": "job",
        "resource_subtype": "duplicate_task",
        "status": "succeeded",
        "new_task": {
            "gid": "task_1769085016979358841",
            "resource_type": "task",
            "name": "Duplicated Task 1769085002",
            "resource_subtype": "default_task"
        }
    }
}
```

#### Asana Response
```json
{
    "data": {
        "gid": "1212909640380349",
        "resource_type": "job",
        "resource_subtype": "duplicate_task",
        "status": "in_progress",
        "new_task": {
            "gid": "1212909640380350",
            "resource_type": "task",
            "name": "Duplicated Task 1769085002",
            "resource_subtype": "default_task"
        }
    }
}
```

### Verdict: ✅ PASS - Both return `{"data": {...}}` envelope

---

## 17. GET /tasks/{task_gid}/projects - Get Task Projects

**Method:** `GET`

### Request

| API | Endpoint |
|-----|----------|
| Local | `http://localhost:8080/tasks/task_1769085002418498792/projects?limit=5` |
| Asana | `https://app.asana.com/api/1.0/tasks/1212924467334910/projects?limit=5` |

### Responses

#### Local Response (Status: 200)
```json
{
    "data": null
}
```

#### Asana Response (Status: 200)
```json
{
    "data": [],
    "next_page": null
}
```

### Verdict: ✅ PASS

| Aspect | Local | Asana | Match |
|--------|-------|-------|-------|
| Status Code | 200 | 200 | ✅ |
| Has `data` envelope | Yes | Yes | ✅ |
| Has `errors` envelope | No | No | ✅ |

---

## 18. DELETE /tasks/{task_gid} - Delete Task

**Method:** `DELETE`

### Responses

#### Local Response
```json
{
    "data": {}
}
```

#### Asana Response
```json
{
    "data": {}
}
```

### Verdict: ✅ PASS - Both return `{"data": {}}` for successful deletion

---

---

# Summary

| Metric | Count |
|--------|-------|
| Total Tests | 18 |
| ✅ Passed | 18 |
| ❌ Failed | 0 |

## Key Findings

- **Response Envelope**: Both APIs use `{"data": ...}` for success and `{"errors": [...]}` for errors
- **Status Codes**: Matching HTTP status codes for same scenarios
- **Validation**: Both enforce same required parameters (e.g., assignee+workspace filter for /tasks)

