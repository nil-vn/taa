# Domain Glossary

**Status:** Accepted for MVP  
**Source of truth:** `spec.md`  
**Last updated:** 2026-07-24

Tài liệu này định nghĩa thuật ngữ và enum chuẩn dùng thống nhất trong database, Go, OpenAPI, frontend và test. Tên kỹ thuật dùng `snake_case`; UI có thể dịch nhãn nhưng không thay đổi giá trị enum.

## 1. Tổ chức và danh tính

| Thuật ngữ | Định nghĩa | Không được hiểu là |
|---|---|---|
| Tenant / Workspace | Không gian dữ liệu độc lập của một agency; đơn vị cách ly dữ liệu và cấu hình cao nhất trong MVP | Client hoặc một deployment riêng |
| Client | Doanh nghiệp thuê agency tuyển dụng; luôn thuộc đúng một tenant | Tenant độc lập |
| User | Danh tính nhân sự nội bộ có thể tham gia nhiều tenant | Candidate |
| Membership | Quan hệ giữa User và Tenant, chứa role và trạng thái trong tenant đó | Assignment vào một job/client |
| Assignment | Phạm vi một membership được phân công vào client, job hoặc interview | Quyền toàn tenant |
| Candidate | Hồ sơ một cá nhân trong talent pool của tenant | Tài khoản staff hoặc một lần ứng tuyển |
| Actor | Chủ thể thực hiện request/action: staff, candidate, system hoặc anonymous | Chỉ User |
| Authorization Scope | Phạm vi bất biến được server resolve và gắn trong ActorContext; candidate dùng magic purpose/resource, system dùng operation/resource, anonymous dùng public action/resource | Dữ liệu `tenant_id`, action hoặc resource do client tự khai |
| Owner | Membership sở hữu tenant; mỗi tenant luôn có đúng một Owner đang hoạt động | Admin thông thường |

### Role enum

| API value | Ý nghĩa |
|---|---|
| `owner` | Toàn quyền tenant, chuyển ownership và thao tác quản trị cao nhất |
| `admin` | Quản trị tenant nhưng không chuyển ownership hoặc vô hiệu hóa Owner |
| `recruiter` | Vận hành tuyển dụng trong client/job được phân công |
| `hiring_manager` | Duyệt và đánh giá trong client/job được phân công |
| `interviewer` | Xem phạm vi tối thiểu và nộp scorecard cho interview được phân công |

Candidate không phải membership role. Candidate được authorize bằng magic link gắn với resource và purpose.

### Non-staff authorization scope

`ActorContext` luôn chứa scope bất biến phù hợp trust model; không được tạo
candidate, system hoặc anonymous actor chỉ với tenant:

| Actor | Action/purpose enum | Resource binding |
|---|---|---|
| Candidate | `assessment_access`, `application_access`, `interview_response` | Resource mà magic token đã xác minh; policy domain áp dụng các tổ hợp được phép trong authorization matrix |
| System | `email_delivery`, `ai_processing`, `file_scan`, `retention_cleanup` | Resource và tenant lấy từ job payload đã xác minh |
| Anonymous | `view_public_job`, `create_public_application`, `upload_public_application_file` | Job `published` đã được resolve server-side |

Scoped resource type dùng các giá trị chuẩn:
`tenant`, `job`, `candidate`, `application`, `assessment_invitation`,
`interview`, `notification`, `ai_artifact`, `file_asset`.

Candidate/system có actor ID đã xác minh. Anonymous không có identity; audit lưu
`actor_type=anonymous` và `actor_id=NULL`, không tạo ID giả hoặc tin identifier
từ client.

### Membership status

| Value | Ý nghĩa |
|---|---|
| `active` | Có thể đăng nhập và thực hiện quyền trong tenant |
| `inactive` | Bị vô hiệu hóa; session và quyền tenant không còn hiệu lực |

Lời mời chưa được chấp nhận thuộc entity Invitation, không tạo membership `pending`.

### Invitation status

| Value | Ý nghĩa |
|---|---|
| `pending` | Còn hiệu lực và chưa được dùng |
| `accepted` | Đã dùng để tạo/liên kết membership |
| `revoked` | Bị Owner/Admin thu hồi |
| `expired` | Quá thời hạn server-side |

## 2. Tuyển dụng

| Thuật ngữ | Định nghĩa |
|---|---|
| Job | Một vị trí/chiến dịch tuyển dụng của Client |
| Job Description (JD) | Nội dung mô tả công việc có version; job xuất bản trỏ tới một version đã duyệt |
| Competency | Tiêu chí năng lực có mô tả, trọng số và rubric |
| Pipeline | Danh sách stage có thứ tự áp dụng cho application của một job |
| Pipeline Stage | Vị trí nghiệp vụ hiện tại trong luồng đang hoạt động; có `key` ổn định và `label` tùy biến |
| Application | Quan hệ Candidate–Job, chứa trạng thái tuyển dụng, current stage, owner và timeline |
| Application Event | Sự kiện append-only mô tả chuyển stage, assignment, decision hoặc thay đổi quan trọng |
| Talent Pool | Góc nhìn tập hợp Candidate của tenant, không phải entity lưu trữ độc lập |

### Client status

| Value | Ý nghĩa |
|---|---|
| `active` | Đang được sử dụng cho hoạt động tuyển dụng |
| `inactive` | Tạm ngừng hoạt động nhưng dữ liệu còn truy cập theo quyền |
| `archived` | Ẩn khỏi luồng mặc định; không nhận job mới |

### Job status

| Value | Ý nghĩa | Chuyển tiếp chính |
|---|---|---|
| `draft` | Đang soạn | `pending_approval`, `archived` |
| `pending_approval` | Chờ người có quyền duyệt | `draft`, `published` |
| `published` | Công khai và nhận application | `paused`, `closed` |
| `paused` | Tạm ẩn và không nhận application | `published`, `closed` |
| `closed` | Dừng nhận application | `archived` |
| `archived` | Trạng thái lưu trữ cuối | Không chuyển tiếp trong MVP |

Không dùng các tên `open`, `active` hoặc `deleted` thay cho Job status.

### JD version status

| Value | Ý nghĩa |
|---|---|
| `draft` | Có thể chỉnh sửa |
| `pending_approval` | Chờ duyệt, không chỉnh sửa trực tiếp |
| `approved` | Bất biến và có thể được job xuất bản tham chiếu |
| `superseded` | Bản đã duyệt cũ được thay bởi version mới |

### Application status và stage

Hai khái niệm phải được lưu riêng:

- `status`: vòng đời tổng thể của application.
- `current_stage_key`: stage trong pipeline khi application đang hoạt động hoặc vừa được tuyển.

| Application status | Ý nghĩa |
|---|---|
| `active` | Đang đi qua pipeline |
| `hired` | Kết thúc thành công; `current_stage_key` được đồng bộ thành `hired` |
| `rejected` | Bị từ chối; bắt buộc có reason |
| `withdrawn` | Candidate rút hồ sơ; bắt buộc có reason |

Pipeline mặc định dùng các key: `applied`, `screening`, `assessment`, `interview`, `offer`, `hired`. Tenant có thể thêm stage hoặc đổi label nhưng không đổi semantic của terminal outcome. `rejected` và `withdrawn` là application status, không phải stage có thứ tự.

## 3. Assessment

| Thuật ngữ | Định nghĩa |
|---|---|
| Assessment Template | Đề đánh giá logic có nhiều version |
| Assessment Version | Snapshot bất biến của hướng dẫn, câu hỏi, rubric và chính sách sau khi được giao |
| Question | Câu hỏi thuộc một assessment version hoặc question bank |
| Assessment Invitation | Quyền candidate thực hiện một assessment version cho một application |
| Attempt | Một lượt bắt đầu làm bài, chứa thời gian và trạng thái |
| Submission | Snapshot câu trả lời đã nộp của một attempt |
| Review | Điểm/nhận xét của reviewer đối với phần cần chấm thủ công |

### Question type

| Value | Ý nghĩa |
|---|---|
| `single_choice` | Chọn đúng một đáp án |
| `multiple_choice` | Chọn nhiều đáp án |
| `free_text` | Câu trả lời văn bản |
| `file_upload` | Nộp một hoặc nhiều tệp theo policy |

### Assessment lifecycle

| Entity | Enum values |
|---|---|
| Assessment version | `draft`, `published`, `archived` |
| Invitation | `scheduled`, `open`, `completed`, `expired`, `revoked` |
| Attempt | `in_progress`, `submitted`, `timed_out` |
| Review | `pending`, `in_review`, `completed` |

## 4. Interview và đánh giá

| Thuật ngữ | Định nghĩa |
|---|---|
| Interview | Lịch phỏng vấn có participants, múi giờ hiển thị và link họp ngoài |
| Scorecard Template | Bộ competency/rubric cần chấm cho một loại phỏng vấn |
| Scorecard | Bản đánh giá của một interviewer cho một application/interview |
| Scorecard Revision | Snapshot bất biến thay thế revision trước; revision trước không bị sửa |
| Recommendation | Khuyến nghị của reviewer, không phải quyết định tuyển dụng |
| Decision | Kết quả cuối do người có quyền xác nhận |

### Interview status

`scheduled`, `completed`, `cancelled`, `no_show`. Reschedule là event tạo version thời gian mới, không phải status.

### Scorecard status

`draft`, `submitted`, `superseded`.

### Recommendation enum

`strong_yes`, `yes`, `no`, `strong_no`.

## 5. AI, file, notification và audit

### AI Artifact

Kết quả AI được lưu cùng use case, source references, provider, model, prompt version, usage và human review. AI Artifact không phải điểm hoặc quyết định cuối.

| Trường trạng thái | Values |
|---|---|
| Processing status | `queued`, `running`, `completed`, `failed`, `cancelled` |
| Human review status | `pending`, `accepted`, `edited`, `rejected` |

### File Asset

Metadata tệp riêng tư; binary nằm trong object storage. Trạng thái chuẩn: `quarantined`, `scanning`, `clean`, `rejected`, `deleted`. Chỉ tệp `clean` được tải bởi người có quyền.

### Notification

Thông điệp email/thông báo và lịch sử delivery. Trạng thái chuẩn: `queued`, `sending`, `sent`, `failed`, `dead_letter`.

### Audit Event

Bản ghi append-only về actor, tenant, action, resource, request ID, timestamp và
metadata an toàn theo allowlist. Audit changes chỉ lưu canonical state
transition hoặc tên field đã thay đổi; field nhạy cảm không bao giờ lưu raw
value. Unknown/generic/nested metadata shape và payload vượt giới hạn bị từ
chối. Audit Event không thay thế Application Event: audit phục vụ bảo mật/truy
vết; application event phục vụ timeline nghiệp vụ.

## 6. API và dữ liệu dùng chung

| Thuật ngữ | Quy ước |
|---|---|
| Public ID | UUID hoặc ULID dạng string; không expose SQLite integer key |
| Timestamp | RFC 3339 UTC, ví dụ `2026-07-23T09:00:00Z` |
| Version | Integer dương tăng mỗi lần update; client gửi version hiện tại |
| Conflict | HTTP `409` với code `version_conflict` khi optimistic lock thất bại |
| Soft delete | Resource có `deleted_at`, bị loại khỏi query mặc định |
| Current tenant | Tenant được resolve từ authenticated session và membership active |
| Magic link purpose | Scope cụ thể `assessment_access`, `application_access`, `interview_response`; phải khớp resource binding và rule của authorization matrix, không dùng chéo purpose |

## 7. Thuật ngữ bị cấm hoặc cần tránh

- Không dùng `company` nếu đang nói Client hoặc Tenant; phải chọn đúng khái niệm.
- Không dùng `applicant` như entity khác Candidate/Application; UI có thể hiển thị “ứng viên”.
- Không gọi AI suggestion là `decision`, `final_score` hoặc `automatic_rejection`.
- Không dùng `role=candidate` trong Membership.
- Không dùng local time trong persistence; luôn lưu UTC.
- Không gọi soft-deleted resource là `archived` nếu domain đã có trạng thái archived riêng.
