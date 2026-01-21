# Workspace & Project API Parity Comparison Report

**Generated:** Wed Jan 21 18:13:50 IST 2026

| Local API | Asana API |
|-----------|-----------|
| http://localhost:8080 | https://app.asana.com/api/1.0 |

---

## 1. GET /workspaces - List all workspaces

**Method:** `GET`

### Request

| API | Endpoint |
|-----|----------|
| Local | `http://localhost:8080/workspaces` |
| Asana | `https://app.asana.com/api/1.0/workspaces` |

### Responses

#### Local Response (Status: 200)
```json
{
    "data": [
        {
            "gid": "workspace_1",
            "resource_type": "workspace",
            "name": "Default Workspace",
            "is_organization": false,
            "created_at": "2026-01-21T12:18:19.916923Z",
            "modified_at": "2026-01-21T12:18:19.916923Z"
        }
    ]
}
```

#### Asana Response (Status: 200)
```json
{
    "data": [
        {
            "gid": "1212886166174467",
            "resource_type": "workspace",
            "name": "My workspace"
        }
    ]
}
```

### Verdict: ✅ PASS - Both return `{"data": ...}` with status 200

---

## 2. GET /workspaces/{workspace_gid} - Get workspace

**Method:** `GET`

### Request

| API | Endpoint |
|-----|----------|
| Local | `http://localhost:8080/workspaces/workspace_1` |
| Asana | `https://app.asana.com/api/1.0/workspaces/1212886166174467` |

### Responses

#### Local Response (Status: 200)
```json
{
    "data": {
        "gid": "workspace_1",
        "resource_type": "workspace",
        "name": "Default Workspace",
        "is_organization": false,
        "created_at": "2026-01-21T12:18:19.916923Z",
        "modified_at": "2026-01-21T12:18:19.916923Z"
    }
}
```

#### Asana Response (Status: 200)
```json
{
    "data": {
        "gid": "1212886166174467",
        "resource_type": "workspace",
        "name": "My workspace",
        "email_domains": [],
        "is_organization": false
    }
}
```

### Verdict: ✅ PASS - Both return `{"data": ...}` with status 200

---

## 3. GET /workspaces/{workspace_gid} - Not found

**Method:** `GET`

### Request

| API | Endpoint |
|-----|----------|
| Local | `http://localhost:8080/workspaces/nonexistent_workspace` |
| Asana | `https://app.asana.com/api/1.0/workspaces/9999999999999` |

### Responses

#### Local Response (Status: 404)
```json
{
    "errors": [
        {
            "message": "Workspace not found",
            "help": "The requested workspace does not exist",
            "phrase": "workspace_not_found"
        }
    ]
}
```

#### Asana Response (Status: 404)
```json
{
    "errors": [
        {
            "message": "workspace: Not a recognized ID: 9999999999999",
            "help": "For more information on API status codes and how to handle them, read the docs on errors: https://developers.asana.com/docs/errors"
        }
    ]
}
```

### Verdict: ✅ PASS - Both return `{"errors": [...]}` with status 404

---

## 4. GET /workspaces/{workspace_gid}/users - List users

**Method:** `GET`

### Request

| API | Endpoint |
|-----|----------|
| Local | `http://localhost:8080/workspaces/workspace_1/users` |
| Asana | `https://app.asana.com/api/1.0/workspaces/1212886166174467/users` |

### Responses

#### Local Response (Status: 200)
```json
{
    "data": [
        {
            "gid": "user_system",
            "resource_type": "user",
            "name": "System User"
        },
        {
            "gid": "user_test",
            "resource_type": "user",
            "name": "Test User"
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
            "gid": "1212886166174455",
            "name": "Basavaprasad Nagur",
            "resource_type": "user"
        }
    ]
}
```

### Verdict: ✅ PASS - Both return `{"data": ...}` with status 200

---

## 5. GET /workspaces/{workspace_gid}/projects - List projects

**Method:** `GET`

### Request

| API | Endpoint |
|-----|----------|
| Local | `http://localhost:8080/workspaces/workspace_1/projects` |
| Asana | `https://app.asana.com/api/1.0/workspaces/1212886166174467/projects` |

### Responses

#### Local Response (Status: 200)
```json
{
    "data": [
        {
            "gid": "project_1",
            "resource_type": "project",
            "name": "Test Project"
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
            "gid": "1212898601609048",
            "name": "Basavaprasad's first project",
            "resource_type": "project"
        }
    ],
    "next_page": null
}
```

### Verdict: ✅ PASS - Both return `{"data": ...}` with status 200

---

## 6. POST /projects - Create project

**Method:** `POST`

### Responses

#### Local Response
```json
{
    "data": {
        "gid": "Parity_Test_Project_1768999430_project",
        "resource_type": "project",
        "name": "Parity Test Project 1768999430",
        "created_at": "2026-01-21T12:43:55.694010471Z",
        "modified_at": "2026-01-21T12:43:55.694010471Z",
        "archived": false,
        "public": false,
        "workspace": {
            "gid": "workspace_1",
            "resource_type": "",
            "name": ""
        }
    }
}
```

#### Asana Response
```json
{
    "data": {
        "gid": "1212910691520460",
        "resource_type": "project",
        "created_at": "2026-01-21T12:43:56.586Z",
        "modified_at": "2026-01-21T12:43:56.586Z",
        "completed": false,
        "due_date": null,
        "due_on": null,
        "current_status_update": null,
        "current_status": null,
        "public": false,
        "privacy_setting": "private",
        "name": "Parity Test Project 1768999430",
        "notes": "",
        "archived": false,
        "workspace": {
            "gid": "1212886166174467",
            "resource_type": "workspace",
            "name": "My workspace"
        },
        "team": {
            "gid": "1212886166174469",
            "resource_type": "team",
            "name": "My workspace"
        },
        "permalink_url": "https://app.asana.com/1/1212886166174467/project/1212910691520460",
        "default_view": "list",
        "default_access_level": "editor",
        "minimum_access_level_for_customization": "editor",
        "minimum_access_level_for_sharing": "editor",
        "start_on": null,
        "color": null,
        "icon": "list",
        "owner": {
            "gid": "1212886166174455",
            "resource_type": "user",
            "name": "Basavaprasad Nagur"
        },
        "completed_at": null,
        "completed_by": null,
        "custom_field_settings": [],
        "custom_fields": [],
        "members": [
            {
                "gid": "1212886166174455",
                "resource_type": "user",
                "name": "Basavaprasad Nagur"
            }
        ],
        "followers": [
            {
                "gid": "1212886166174455",
                "resource_type": "user",
                "name": "Basavaprasad Nagur"
            }
        ]
    }
}
```

### Verdict: ✅ PASS - Both return `{"data": {...}}` with created project
---

## 7. GET /projects - List projects

**Method:** `GET`

### Request

| API | Endpoint |
|-----|----------|
| Local | `http://localhost:8080/projects?workspace=workspace_1` |
| Asana | `https://app.asana.com/api/1.0/projects?workspace=1212886166174467` |

### Responses

#### Local Response (Status: 200)
```json
{
    "data": [
        {
            "gid": "Parity_Test_Project_1768999430_project",
            "resource_type": "project",
            "name": "Parity Test Project 1768999430",
            "created_at": "2026-01-21T12:43:55.69401Z",
            "modified_at": "2026-01-21T12:43:55.69401Z",
            "archived": false,
            "public": false,
            "workspace": {
                "gid": "workspace_1",
                "resource_type": "workspace",
                "name": "Default Workspace"
            }
        },
        {
            "gid": "project_1",
            "resource_type": "project",
            "name": "Test Project",
            "created_at": "2026-01-21T12:18:19.91919Z",
            "modified_at": "2026-01-21T12:18:19.91919Z",
            "archived": false,
            "public": true,
            "workspace": {
                "gid": "workspace_1",
                "resource_type": "workspace",
                "name": "Default Workspace"
            }
        }
    ]
}
```

#### Asana Response (Status: 200)
```json
{
    "data": [
        {
            "gid": "1212898601609048",
            "name": "Basavaprasad's first project",
            "resource_type": "project"
        },
        {
            "gid": "1212910691520460",
            "name": "Parity Test Project 1768999430",
            "resource_type": "project"
        }
    ],
    "next_page": null
}
```

### Verdict: ✅ PASS - Both return `{"data": ...}` with status 200

---

## 8. GET /projects/{project_gid} - Get project

**Method:** `GET`

### Request

| API | Endpoint |
|-----|----------|
| Local | `http://localhost:8080/projects/Parity_Test_Project_1768999430_project` |
| Asana | `https://app.asana.com/api/1.0/projects/1212910691520460` |

### Responses

#### Local Response (Status: 200)
```json
{
    "data": {
        "gid": "Parity_Test_Project_1768999430_project",
        "resource_type": "project",
        "name": "Parity Test Project 1768999430",
        "created_at": "2026-01-21T12:43:55.69401Z",
        "modified_at": "2026-01-21T12:43:55.69401Z",
        "archived": false,
        "public": false,
        "workspace": {
            "gid": "workspace_1",
            "resource_type": "workspace",
            "name": "Default Workspace"
        }
    }
}
```

#### Asana Response (Status: 200)
```json
{
    "data": {
        "gid": "1212910691520460",
        "archived": false,
        "color": "none",
        "completed": false,
        "completed_at": null,
        "created_at": "2026-01-21T12:43:56.586Z",
        "current_status": null,
        "current_status_update": null,
        "custom_fields": [],
        "custom_field_settings": [],
        "default_access_level": "editor",
        "default_view": "list",
        "due_on": null,
        "due_date": null,
        "followers": [
            {
                "gid": "1212886166174455",
                "name": "Basavaprasad Nagur",
                "resource_type": "user"
            }
        ],
        "members": [
            {
                "gid": "1212886166174455",
                "name": "Basavaprasad Nagur",
                "resource_type": "user"
            }
        ],
        "minimum_access_level_for_customization": "editor",
        "minimum_access_level_for_sharing": "editor",
        "modified_at": "2026-01-21T12:43:58.510Z",
        "name": "Parity Test Project 1768999430",
        "notes": "",
        "owner": {
            "gid": "1212886166174455",
            "name": "Basavaprasad Nagur",
            "resource_type": "user"
        },
        "permalink_url": "https://app.asana.com/1/1212886166174467/project/1212910691520460",
        "privacy_setting": "private",
        "public": false,
        "resource_type": "project",
        "start_on": null,
        "team": {
            "gid": "1212886166174469",
            "name": "My workspace",
            "resource_type": "team"
        },
        "workspace": {
            "gid": "1212886166174467",
            "name": "My workspace",
            "resource_type": "workspace"
        }
    }
}
```

### Verdict: ✅ PASS - Both return `{"data": ...}` with status 200

---

## 9. PUT /projects/{project_gid} - Update project

**Method:** `PUT`

### Request

| API | Endpoint |
|-----|----------|
| Local | `http://localhost:8080/projects/Parity_Test_Project_1768999430_project` |
| Asana | `https://app.asana.com/api/1.0/projects/1212910691520460` |

### Responses

#### Local Response (Status: 200)
```json
{
    "data": {
        "gid": "Parity_Test_Project_1768999430_project",
        "resource_type": "project",
        "name": "Updated Project Name",
        "created_at": "2026-01-21T12:43:55.69401Z",
        "modified_at": "2026-01-21T12:44:03.57987Z",
        "archived": false,
        "public": false,
        "workspace": {
            "gid": "workspace_1",
            "resource_type": "workspace",
            "name": "Default Workspace"
        }
    }
}
```

#### Asana Response (Status: 200)
```json
{
    "data": {
        "gid": "1212910691520460",
        "resource_type": "project",
        "created_at": "2026-01-21T12:43:56.586Z",
        "modified_at": "2026-01-21T12:43:58.510Z",
        "due_date": null,
        "due_on": null,
        "current_status_update": null,
        "current_status": null,
        "public": false,
        "privacy_setting": "private",
        "name": "Updated Project Name",
        "notes": "",
        "archived": false,
        "workspace": {
            "gid": "1212886166174467",
            "resource_type": "workspace",
            "name": "My workspace"
        },
        "permalink_url": "https://app.asana.com/1/1212886166174467/project/1212910691520460",
        "default_view": "list",
        "default_access_level": "editor",
        "minimum_access_level_for_customization": "editor",
        "minimum_access_level_for_sharing": "editor",
        "start_on": null,
        "color": null,
        "icon": "list",
        "completed": false,
        "completed_at": null,
        "completed_by": null,
        "custom_field_settings": [],
        "custom_fields": [],
        "owner": {
            "gid": "1212886166174455",
            "resource_type": "user",
            "name": "Basavaprasad Nagur"
        },
        "members": [
            {
                "gid": "1212886166174455",
                "resource_type": "user",
                "name": "Basavaprasad Nagur"
            }
        ],
        "team": {
            "gid": "1212886166174469",
            "resource_type": "team",
            "name": "My workspace"
        },
        "followers": [
            {
                "gid": "1212886166174455",
                "resource_type": "user",
                "name": "Basavaprasad Nagur"
            }
        ]
    }
}
```

### Verdict: ✅ PASS - Both return `{"data": ...}` with status 200

---

## 10. GET /projects/{project_gid} - Not found

**Method:** `GET`

### Request

| API | Endpoint |
|-----|----------|
| Local | `http://localhost:8080/projects/nonexistent_project` |
| Asana | `https://app.asana.com/api/1.0/projects/9999999999999` |

### Responses

#### Local Response (Status: 404)
```json
{
    "errors": [
        {
            "message": "Project not found",
            "help": "The requested project does not exist",
            "phrase": "project_not_found"
        }
    ]
}
```

#### Asana Response (Status: 404)
```json
{
    "errors": [
        {
            "message": "project: Not a recognized ID: 9999999999999",
            "help": "For more information on API status codes and how to handle them, read the docs on errors: https://developers.asana.com/docs/errors"
        }
    ]
}
```

### Verdict: ✅ PASS - Both return `{"errors": [...]}` with status 404

---

## 11. POST /projects/{project_gid}/sections - Create section

**Method:** `POST`

### Request

| API | Endpoint |
|-----|----------|
| Local | `http://localhost:8080/projects/Parity_Test_Project_1768999430_project/sections` |
| Asana | `https://app.asana.com/api/1.0/projects/1212910691520460/sections` |

### Responses

#### Local Response (Status: 201)
```json
{
    "data": {
        "gid": "Test_Section_1768999430_section_Parity_Test_Project_1768999430_project",
        "resource_type": "section",
        "name": "Test Section 1768999430"
    }
}
```

#### Asana Response (Status: 201)
```json
{
    "data": {
        "gid": "1212910690722132",
        "resource_type": "section",
        "created_at": "2026-01-21T12:44:06.875Z",
        "name": "Test Section 1768999430",
        "project": {
            "gid": "1212910691520460",
            "resource_type": "project",
            "name": "Updated Project Name"
        }
    }
}
```

### Verdict: ✅ PASS - Both return `{"data": ...}` with status 201

---

## 12. GET /projects/{project_gid}/sections - List sections

**Method:** `GET`

### Request

| API | Endpoint |
|-----|----------|
| Local | `http://localhost:8080/projects/Parity_Test_Project_1768999430_project/sections` |
| Asana | `https://app.asana.com/api/1.0/projects/1212910691520460/sections` |

### Responses

#### Local Response (Status: 200)
```json
{
    "data": [
        {
            "gid": "Test_Section_1768999430_section_Parity_Test_Project_1768999430_project",
            "resource_type": "section",
            "name": "Test Section 1768999430"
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
            "gid": "1212910691520488",
            "name": "Untitled section",
            "resource_type": "section"
        },
        {
            "gid": "1212910690722132",
            "name": "Test Section 1768999430",
            "resource_type": "section"
        }
    ],
    "next_page": null
}
```

### Verdict: ✅ PASS - Both return `{"data": ...}` with status 200

---

## 13. DELETE /projects/{project_gid} - Delete project

**Method:** `DELETE`

### Request

| API | Endpoint |
|-----|----------|
| Local | `http://localhost:8080/projects/Parity_Test_Project_1768999430_project` |
| Asana | `https://app.asana.com/api/1.0/projects/1212910691520460` |

### Responses

#### Local Response (Status: 200)
```json
{
    "data": {}
}
```

#### Asana Response (Status: 200)
```json
{
    "data": {}
}
```

### Verdict: ✅ PASS - Both return `{"data": ...}` with status 200

---

# Summary

| Metric | Count |
|--------|-------|
| Total Tests | 13 |
| ✅ Passed | 13 |
| ⚠️ Partial | 0 |

## Key Findings

- **Response Envelope**: Both APIs use `{"data": ...}` for success and `{"errors": [...]}` for errors
- **Workspace endpoints**: List, Get, Users, Projects all working correctly
- **Project endpoints**: CRUD operations, Sections all working correctly

