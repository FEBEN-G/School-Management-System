# Phase 4: Exams, Grades, Reporting (Stub) — Complete ✅

## Implemented
- Models & migrations: Exam, Mark, GradeScale, ReportArtifact (PDF stub).
- Services/handlers:
  - Exams: `POST /exams`, `GET /exams`.
  - Marks: `POST /marks`, `POST /marks/bulk`, `GET /marks`.
  - Auto-grade: If grade is empty, compute from GradeScale by percent.
  - Report stub: `GenerateReportStub` writes a placeholder ReportArtifact (ready for PDF integration).
- Routes with RBAC:
  - Admin: exams and marks CRUD/bulk via protected group.
- Pagination: applied to marks and exams via shared helper.
- Tests:
  - Grade calculation helper (`computeGradeFromScales`) with multiple ranges.
  - All existing tests still pass (`go test ./...`).

## How grading works
- If a mark payload omits `grade`, the service computes it:
  - percent = (obtained / total) * 100
  - looks up `GradeScale` rows (MinScore/MaxScore) and assigns GradeLetter
  - if no match or no scales, leaves grade empty

## Endpoints
- `POST /exams` — create exam (admin)
- `GET /exams` — list exams (paginated)
- `POST /marks` — create single mark (admin)
- `POST /marks/bulk` — bulk create marks (admin)
- `GET /marks` — list marks (paginated)

## Testing
```bash
cd backend
go test ./...
```

## Next (Phase 5)
- Finance & payments (Chapa/Telebirr) and reconciliation.
- More robust reporting (PDF generation, storage URLs).
- Filters/search for marks (by exam, subject, student) and exams (by term/date).

