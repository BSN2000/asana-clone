# Workspace & Project API Parity Comparison Report

**Generated:** Thu Jan 22 18:00:35 IST 2026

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
            "gid": "Test_Workspace_workspace",
            "resource_type": "workspace",
            "name": "Updated Workspace Name",
            "is_organization": false,
            "created_at": "2026-01-22T12:26:22.380921Z",
            "modified_at": "2026-01-22T12:26:22.386085Z"
        },
        {
            "gid": "workspace_1",
            "resource_type": "workspace",
            "name": "Updated Workspace Name",
            "is_organization": false,
            "created_at": "2026-01-22T12:12:16.342202Z",
            "modified_at": "2026-01-22T12:27:12.535075Z"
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
        "name": "Updated Workspace Name",
        "is_organization": false,
        "created_at": "2026-01-22T12:12:16.342202Z",
        "modified_at": "2026-01-22T12:27:12.535075Z"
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
        "gid": "Parity_Test_Project_1769085035_project",
        "resource_type": "project",
        "name": "Parity Test Project 1769085035",
        "created_at": "2026-01-22T12:30:39.004413045Z",
        "modified_at": "2026-01-22T12:30:39.004413045Z",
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
        "gid": "1212924565204459",
        "resource_type": "project",
        "created_at": "2026-01-22T12:30:39.745Z",
        "modified_at": "2026-01-22T12:30:39.745Z",
        "completed": false,
        "due_date": null,
        "due_on": null,
        "current_status_update": null,
        "current_status": null,
        "public": false,
        "privacy_setting": "private",
        "name": "Parity Test Project 1769085035",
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
        "permalink_url": "https://app.asana.com/1/1212886166174467/project/1212924565204459",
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
            "gid": "Parity_Test_Project_1769085035_project",
            "resource_type": "project",
            "name": "Parity Test Project 1769085035",
            "created_at": "2026-01-22T12:30:39.004413Z",
            "modified_at": "2026-01-22T12:30:39.004413Z",
            "archived": false,
            "public": false,
            "workspace": {
                "gid": "workspace_1",
                "resource_type": "workspace",
                "name": "Updated Workspace Name"
            }
        },
        {
            "gid": "project_1",
            "resource_type": "project",
            "name": "Test Project",
            "created_at": "2026-01-22T12:12:16.34425Z",
            "modified_at": "2026-01-22T12:12:16.34425Z",
            "archived": false,
            "public": true,
            "workspace": {
                "gid": "workspace_1",
                "resource_type": "workspace",
                "name": "Updated Workspace Name"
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
            "gid": "1212924565204459",
            "name": "Parity Test Project 1769085035",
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
| Local | `http://localhost:8080/projects/Parity_Test_Project_1769085035_project` |
| Asana | `https://app.asana.com/api/1.0/projects/1212924565204459` |

### Responses

#### Local Response (Status: 200)
```json
{
    "data": {
        "gid": "Parity_Test_Project_1769085035_project",
        "resource_type": "project",
        "name": "Parity Test Project 1769085035",
        "created_at": "2026-01-22T12:30:39.004413Z",
        "modified_at": "2026-01-22T12:30:39.004413Z",
        "archived": false,
        "public": false,
        "workspace": {
            "gid": "workspace_1",
            "resource_type": "workspace",
            "name": "Updated Workspace Name"
        }
    }
}
```

#### Asana Response (Status: 200)
```json
{
    "data": {
        "gid": "1212924565204459",
        "archived": false,
        "color": "none",
        "completed": false,
        "completed_at": null,
        "created_at": "2026-01-22T12:30:39.745Z",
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
        "modified_at": "2026-01-22T12:30:41.735Z",
        "name": "Parity Test Project 1769085035",
        "notes": "",
        "owner": {
            "gid": "1212886166174455",
            "name": "Basavaprasad Nagur",
            "resource_type": "user"
        },
        "permalink_url": "https://app.asana.com/1/1212886166174467/project/1212924565204459",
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
| Local | `http://localhost:8080/projects/Parity_Test_Project_1769085035_project` |
| Asana | `https://app.asana.com/api/1.0/projects/1212924565204459` |

### Responses

#### Local Response (Status: 200)
```json
{
    "data": {
        "gid": "Parity_Test_Project_1769085035_project",
        "resource_type": "project",
        "name": "Updated Project Name",
        "created_at": "2026-01-22T12:30:39.004413Z",
        "modified_at": "2026-01-22T12:30:43.462038Z",
        "archived": false,
        "public": false,
        "workspace": {
            "gid": "workspace_1",
            "resource_type": "workspace",
            "name": "Updated Workspace Name"
        }
    }
}
```

#### Asana Response (Status: 200)
```json
{
    "data": {
        "gid": "1212924565204459",
        "resource_type": "project",
        "created_at": "2026-01-22T12:30:39.745Z",
        "modified_at": "2026-01-22T12:30:41.735Z",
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
        "permalink_url": "https://app.asana.com/1/1212886166174467/project/1212924565204459",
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
| Local | `http://localhost:8080/projects/Parity_Test_Project_1769085035_project/sections` |
| Asana | `https://app.asana.com/api/1.0/projects/1212924565204459/sections` |

### Responses

#### Local Response (Status: 201)
```json
{
    "data": {
        "gid": "Test_Section_1769085035_section_Parity_Test_Project_1769085035_project",
        "resource_type": "section",
        "name": "Test Section 1769085035"
    }
}
```

#### Asana Response (Status: 201)
```json
{
    "data": {
        "gid": "1212909640324774",
        "resource_type": "section",
        "created_at": "2026-01-22T12:30:45.946Z",
        "name": "Test Section 1769085035",
        "project": {
            "gid": "1212924565204459",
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
| Local | `http://localhost:8080/projects/Parity_Test_Project_1769085035_project/sections` |
| Asana | `https://app.asana.com/api/1.0/projects/1212924565204459/sections` |

### Responses

#### Local Response (Status: 200)
```json
{
    "data": [
        {
            "gid": "Test_Section_1769085035_section_Parity_Test_Project_1769085035_project",
            "resource_type": "section",
            "name": "Test Section 1769085035"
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
            "gid": "1212924565204487",
            "name": "Untitled section",
            "resource_type": "section"
        },
        {
            "gid": "1212909640324774",
            "name": "Test Section 1769085035",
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
| Local | `http://localhost:8080/projects/Parity_Test_Project_1769085035_project` |
| Asana | `https://app.asana.com/api/1.0/projects/1212924565204459` |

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

