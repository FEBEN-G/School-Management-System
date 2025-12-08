# Requirements Documentation

## Overview

This document outlines the functional and non-functional requirements for the School Management System.

## Functional Requirements

### 2.1 Users & Roles
- Roles: super_admin, school_admin, principal, accountant, teacher, student, parent, support
- Each user has login credentials, profile (name, email, phone), optional 2FA (TOTP/SMS), and role-based permissions

### 2.2 School Structure
- Supports KG1..KG3, Grades 1..12
- Each grade may have multiple sections
- Multi-school support (future), but initial delivery is single-school-ready

### 2.3 Core Modules
- User Management: CRUD users, role assignment, parent–student linkage
- Class/Section/Subject Management: Create classes, sections, subjects, assign teachers
- Enrollment: Student enrollment per section, academic year management
- Attendance: Teacher marks attendance (Full Local Mode supported)
- Timetable: Weekly timetable per section
- Exams & Marks: Create exam events, upload marks (bulk), custom rubrics, grading calculations
- Fees & Payments: Fee structure per student or class, online and offline payments
- Announcements: Admins/teachers post announcements
- File & Media Storage: Student photos, assignment files stored in S3/DigitalOcean Spaces

## Non-Functional Requirements

- Scalability: Support 6k+ students, 200 teachers
- Availability: Full Local Mode for offline operation
- Security: JWT access, refresh tokens, bcrypt password hashing, TOTP 2FA, RBAC
- Performance: REST operations <300ms in LAN; cloud responses <1s
- Observability: Structured logging, Prometheus metrics, alerting
- Maintainability: Clean modular code, automated tests, migrations, CI/CD

## Key Numbers

- 200 teachers
- 6,000 students
- ~6,000 parents
- Multiple admin roles

See the full requirements document for detailed specifications.



