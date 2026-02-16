package authz

default allow = false

# ---- Role permissions (RBAC) ----
# Simple allow: teacher can read courses in same school
allow if {
  input.user.role == "teacher"
  input.action == "course.read"
  input.resource.school_id == input.user.school_id
}
