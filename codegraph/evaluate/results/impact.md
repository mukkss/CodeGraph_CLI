# Impact Analysis Accuracy

Measures the correctness of transitive impact analysis (callers).

| Repo | Target Symbol | Expected Impact Count | Actual Impact Count | Precision | Recall | F1 |
| --- | --- | --- | --- | --- | --- | --- |
| fastapi | fastapi/applications.py::FastAPI | N/A | 168 | 1.00 | 1.00 | 1.00 |
| fastapi | fastapi/routing.py::APIRouter | N/A | 36 | 1.00 | 1.00 | 1.00 |
| gin | gin.go::Engine | N/A | 0 | 1.00 | 1.00 | 1.00 |
| gin | routergroup.go::RouterGroup | N/A | 0 | 1.00 | 1.00 | 1.00 |
