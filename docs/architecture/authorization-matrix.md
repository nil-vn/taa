# Authorization Matrix

**Status:** Accepted for MVP  
**Model:** Deny by default, authorize in backend service/policy layer  
**Last updated:** 2026-07-24

## 1. Actors và scope

| Ký hiệu | Actor | Scope tối đa |
|---|---|---|
| O | Owner | Toàn tenant; thêm quyền chuyển ownership |
| A | Admin | Toàn tenant, trừ ownership và các thao tác dành riêng Owner |
| R | Recruiter | Client/job được phân công và resource tuyển dụng liên quan |
| H | Hiring Manager | Client/job được phân công; chủ yếu review/approve/evaluate |
| I | Interviewer | Interview/application/scorecard được phân công, dữ liệu tối thiểu |
| C | Candidate | Resource được magic link cho phép theo candidate/application/purpose |
| S | System worker | Chỉ operation và tenant/resource trong payload job đã xác minh |
| P | Anonymous public | Chỉ public job và public application endpoint |

Scope notation:

- **T:** toàn tenant.
- **Asg:** chỉ resource nằm trong assignment hợp lệ.
- **Own:** chỉ resource thuộc candidate/magic token.
- **Self:** chỉ hồ sơ/preference/session của chính user.
- **Public:** dữ liệu đã publish.
- **—:** deny.

Candidate, system và anonymous scope là dữ liệu bất biến trong ActorContext,
được tạo sau khi server đã xác minh token/job payload/public resource. Policy
phải đối chiếu tenant và resource trước action: tenant/resource ngoài scope trả
`404 resource_not_found`; resource đúng scope nhưng sai magic purpose, system
operation hoặc public action trả `403 forbidden`.

Mọi quyền bên dưới còn yêu cầu resource cùng `tenant_id`, membership `active`, resource chưa bị soft-delete và validation nghiệp vụ hợp lệ.

## 2. Ma trận quyền

| Resource / Action | O | A | R | H | I | C | S | P |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Tenant: xem thông tin | T | T | T | T | T | — | T | — |
| Tenant: sửa settings/branding/email | T | T | — | — | — | — | — | — |
| Tenant: chuyển ownership | T | — | — | — | — | — | — | — |
| User preference: xem/sửa | Self | Self | Self | Self | Self | — | — | — |
| Member: list/view | T | T | T | Asg | — | — | — | — |
| Member: invite/change role/deactivate | T | T* | — | — | — | — | — | — |
| Client: create | T | T | T | — | — | — | — | — |
| Client: list/view | T | T | Asg | Asg | — | — | — | — |
| Client: update/archive | T | T | Asg | — | — | — | — | — |
| Assignment: manage | T | T | Asg** | — | — | — | — | — |
| Job: create | T | T | Asg | — | — | — | — | — |
| Job/JD/competency/form: view | T | T | Asg | Asg | Asg*** | — | T | Public† |
| Job/JD/competency/form: edit | T | T | Asg | — | — | — | — | — |
| JD: request approval | T | T | Asg | — | — | — | — | — |
| JD: approve/reject | T | T | — | Asg | — | — | — | — |
| Job: publish/pause/close/archive | T | T | Asg | — | — | — | — | — |
| Public job: view | T | T | T | T | T | Own | T | Public |
| Candidate: create via public application | T | T | Asg | — | — | Own | T | Public |
| Candidate/talent pool: list/view | T | T | Asg | Asg | Asg*** | Own | T | — |
| Candidate: update/tag/dedup review | T | T | Asg | — | — | Own†† | — | — |
| Candidate: export | T | T | Asg | — | — | — | T | — |
| Application: list/view | T | T | Asg | Asg | Asg*** | Own | T | — |
| Application: assign owner | T | T | Asg | — | — | — | — | — |
| Application: move stage/bulk action | T | T | Asg | — | — | — | — | — |
| Application: reject | T | T | Asg | Asg‡ | — | — | — | — |
| Application: mark hired | T | T | Asg | Asg‡ | — | — | — | — |
| Application: withdraw | T | T | Asg | — | — | Own | — | — |
| Assessment/question bank: create/edit | T | T | Asg | — | — | — | — | — |
| Assessment/rubric: view | T | T | Asg | Asg | Asg*** | Own§ | T | — |
| Assessment: assign/send/extend/revoke | T | T | Asg | — | — | — | T | — |
| Submission: start/autosave/submit | — | — | — | — | — | Own§ | T | — |
| Submission: view | T | T | Asg | Asg | Asg*** | Own | T | — |
| Submission: manual review/final score | T | T | Asg | Asg | — | — | — | — |
| Interview: create/reschedule/cancel | T | T | Asg | Asg | — | — | T | — |
| Interview: view | T | T | Asg | Asg | Asg | Own§§ | T | — |
| Scorecard template: create/edit | T | T | Asg | Asg | — | — | — | — |
| Scorecard: draft/submit | T | T | Asg | Asg | Asg | — | — | — |
| Scorecard: view aggregate | T | T | Asg | Asg | Asg¶ | — | T | — |
| AI artifact: request | T | T | Asg | Asg | — | — | T | — |
| AI artifact: view/review | T | T | Asg | Asg | Asg*** | — | T | — |
| File: upload | T | T | Asg | Asg | Asg | Own§ | T | Public††† |
| File: download/delete | T | T | Asg | Asg | Asg*** | Own | T | — |
| Notification/template: configure | T | T | — | — | — | — | — | — |
| Notification: send operational event | T | T | Asg | Asg | — | — | T | — |
| Report/dashboard: view | T | T | Asg | Asg | — | — | T | — |
| Report: export | T | T | Asg | — | — | — | T | — |
| Audit log: view | T | T | — | — | — | — | T | — |
| Audit log: update/delete | — | — | — | — | — | — | — | — |
| Search workspace | T | T | Asg | Asg | Asg | — | — | — |
| Data retention/hard delete job | T | T | — | — | — | — | T | — |

Ghi chú:

- `*` Admin không thể tạo/chuyển role Owner, deactivate Owner hoặc tự nâng quyền.
- `**` Recruiter chỉ phân công member hợp lệ trong client/job mà recruiter quản lý; không thay role.
- `***` Interviewer chỉ nhận field tối thiểu cần cho interview/scorecard; không thấy notes, report hoặc PII ngoài phạm vi.
- `†` Public chỉ nhận approved JD và application form public-safe khi job `published`.
- `††` Candidate chỉ cập nhật field được phép qua candidate access flow; không sửa internal notes/tags.
- `‡` Hiring Manager chỉ thực hiện final decision khi job assignment có capability `can_decide`; mặc định chỉ recommend.
- `§` Magic link phải có purpose `assessment_access`, đúng invitation và còn hiệu lực.
- `§§` Magic link phải có purpose `interview_response` hoặc `application_access`; không lộ internal notes/scorecards.
- `¶` Interviewer mặc định chỉ xem scorecard của mình; chỉ xem aggregate sau khi submit và khi job policy cho phép.
- `†††` Anonymous chỉ upload trong public application flow đã rate-limit; file ở quarantine và chưa được tải lại.

## 3. Security classes cho endpoint

| Class | Authentication | CSRF | Tenant resolution | Ví dụ |
|---|---|---|---|---|
| Public | Không | Không | Từ public job slug/resource | Xem job, gửi application |
| Staff read | Cookie session | Không | Session + active membership | List client/job/candidate |
| Staff mutation | Cookie session | Có | Session + active membership | Update job, move stage |
| Candidate | Bearer magic token | Không | Token claims/reference lookup | Assessment, application access |
| System | Không public; worker-internal | Không | Job payload + DB verification | Email/AI/cleanup handlers |
| Health | Không | Không | Không | Liveness/readiness |

## 4. Enforcement order

Mỗi request phải kiểm tra theo thứ tự:

1. Xác thực actor/session/token.
2. Resolve current tenant và active membership hoặc magic-link resource.
3. Tải resource bằng query đã tenant-scope; không query global rồi kiểm tra sau.
4. Kiểm tra role, assignment và capability cụ thể.
5. Kiểm tra trạng thái nghiệp vụ/version.
6. Thực hiện mutation và ghi audit trong cùng transaction khi cần.

Đối với resource tồn tại nhưng ngoài tenant/phạm vi, API trả `404 resource_not_found` để không leak existence. `403 forbidden` chỉ dùng khi resource đã hợp lệ trong scope nhưng actor thiếu action permission.

## 5. Test obligations

- Mỗi resource API có test Owner/Admin happy path, scoped-role happy path và deny case.
- Mọi endpoint nhận ID có test ID thuộc tenant khác.
- Search, report, export và file download phải test tenant + assignment filtering riêng.
- Deactivate membership phải làm session mất quyền ngay request tiếp theo.
- Magic token phải test sai purpose, sai resource, hết hạn, revoke và replay.
- UI permission test chỉ bổ sung trải nghiệm; backend authorization test là bắt buộc.
