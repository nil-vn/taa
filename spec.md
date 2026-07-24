# Recruitment Automation Platform — Product & Technical Specification

## 1. Tổng quan

### 1.1. Mục đích

Xây dựng một nền tảng tự động hóa tuyển dụng dành cho agency tuyển dụng, có khả năng mở rộng thành SaaS. Hệ thống hỗ trợ toàn bộ quy trình từ tiếp nhận nhu cầu tuyển dụng, xây dựng JD và khung năng lực, thu nhận hồ sơ, quản lý pipeline, tổ chức bài đánh giá và phỏng vấn, đến tổng hợp kết quả và đề xuất ứng viên phù hợp.

MVP ưu tiên một quy trình tuyển dụng hoàn chỉnh, có thể vận hành thực tế. AI đóng vai trò trợ lý; mọi nội dung, điểm số hoặc đề xuất do AI tạo ra đều phải được con người kiểm tra và phê duyệt trước khi sử dụng.

### 1.2. Đối tượng khách hàng

- Agency tuyển dụng nhỏ và vừa.
- Mỗi agency là một tenant/workspace độc lập.
- Một agency có thể quản lý nhiều khách hàng doanh nghiệp (client), chiến dịch và vị trí tuyển dụng.

### 1.3. Mục tiêu của MVP

- Tập trung dữ liệu khách hàng, vị trí, ứng viên và hoạt động tuyển dụng trên một hệ thống.
- Cho phép recruiter vận hành quy trình từ lúc tạo vị trí đến khi đưa ra quyết định tuyển dụng.
- Cung cấp trang tuyển dụng và form ứng tuyển do nền tảng tự host.
- Giảm công việc thủ công khi soạn JD, sàng lọc hồ sơ, tạo câu hỏi và tổng hợp đánh giá bằng AI có kiểm duyệt.
- Hỗ trợ ứng viên tham gia quy trình bằng magic link, không bắt buộc tạo tài khoản.
- Tạo nền tảng kỹ thuật có thể mở rộng thành SaaS, tích hợp dịch vụ ngoài và chuyển sang cloud database sau này.

### 1.4. Chỉ số thành công ban đầu

- Recruiter có thể tạo và xuất bản một vị trí tuyển dụng mà không cần hỗ trợ kỹ thuật.
- Ứng viên hoàn tất ứng tuyển và bài đánh giá qua trình duyệt.
- Toàn bộ lịch sử xử lý một application được truy vết trong audit log.
- Không có dữ liệu nghiệp vụ bị truy cập chéo giữa các tenant.
- Lỗi hoặc việc vô hiệu hóa AI không làm gián đoạn quy trình tuyển dụng thủ công.

## 2. Phạm vi

### 2.1. Trong phạm vi MVP

- Quản lý workspace agency, client, thành viên và phân quyền.
- Quản lý vị trí/chiến dịch tuyển dụng, JD và khung năng lực.
- Xuất bản trang tuyển dụng công khai và tiếp nhận hồ sơ trực tuyến.
- Quản lý ứng viên, talent pool, application và pipeline tuyển dụng.
- Thiết kế, giao và chấm bài đánh giá gồm trắc nghiệm, tự luận và nộp tệp.
- Quản lý lịch phỏng vấn và link phòng họp do người dùng cung cấp.
- Scorecard, nhận xét, tổng hợp đánh giá và quyết định tuyển dụng.
- Email thông báo, lời mời, nhắc hạn và magic link.
- AI hỗ trợ tạo nội dung, tóm tắt và đề xuất có kiểm duyệt.
- Audit log, tìm kiếm, lọc, phân trang, nhập/xuất dữ liệu cơ bản.

### 2.2. Ngoài phạm vi MVP

- Video call native, ghi hình cuộc gọi hoặc AI interviewer thời gian thực.
- Code runner, môi trường sandbox chạy mã và proctoring/chống gian lận nâng cao.
- Tự động đăng bài lên job board bên ngoài.
- Đồng bộ hai chiều với Google/Microsoft Calendar, HRIS hoặc CRM.
- SSO/SAML, SCIM và phân quyền tùy biến cấp doanh nghiệp.
- Billing, subscription, quota theo gói và marketplace.
- Ứng dụng mobile native, multi-region và active-active deployment.
- AI tự động loại ứng viên hoặc tự đưa ra quyết định tuyển dụng.

## 3. Người dùng và phân quyền

### 3.1. Vai trò

| Vai trò | Phạm vi | Quyền chính |
|---|---|---|
| Agency Owner | Toàn tenant | Quản lý workspace, thành viên, cấu hình, client và toàn bộ dữ liệu tuyển dụng |
| Agency Admin | Toàn tenant | Gần tương đương Owner nhưng không chuyển quyền sở hữu hoặc xóa workspace |
| Recruiter | Theo client/job được phân công | Quản lý job, ứng viên, pipeline, bài đánh giá, lịch và trao đổi tuyển dụng |
| Hiring Manager | Theo client/job được phân công | Xem ứng viên, tham gia đánh giá, duyệt JD và đưa khuyến nghị |
| Interviewer | Theo interview/application được phân công | Xem thông tin cần thiết và hoàn thành scorecard |
| Candidate | Theo magic link và application | Cập nhật thông tin được phép, làm bài, xem lịch và phản hồi lời mời |

### 3.2. Nguyên tắc phân quyền

- Mọi dữ liệu nghiệp vụ phải thuộc một `tenant_id` và được kiểm tra tenant ở backend.
- Client nằm trong tenant, không phải một tenant riêng.
- Hiring Manager và Interviewer chỉ thấy client, job và application được phân công.
- Candidate không được truy cập giao diện nội bộ hoặc dữ liệu của ứng viên khác.
- Quyền phải được kiểm tra tại API/service layer; ẩn nút trên frontend không được xem là biện pháp bảo mật.
- Các hành động nhạy cảm như thay đổi quyền, xuất dữ liệu, xóa hồ sơ và thay đổi quyết định phải được ghi audit log.

## 4. Luồng nghiệp vụ chính

### 4.1. Thiết lập agency và client

1. Owner tạo workspace hoặc được khởi tạo workspace khi triển khai.
2. Owner/Admin mời thành viên qua email và gán vai trò.
3. Recruiter tạo client, thông tin liên hệ và nhóm Hiring Manager.
4. Thành viên chấp nhận lời mời, đặt mật khẩu và đăng nhập.

### 4.2. Tạo và xuất bản vị trí

1. Recruiter tạo job cho một client, nhập yêu cầu, số lượng, địa điểm và hình thức làm việc.
2. Recruiter tự soạn hoặc yêu cầu AI gợi ý JD và khung năng lực.
3. Hiring Manager nhận yêu cầu duyệt nếu được cấu hình.
4. Recruiter cấu hình application form, pipeline và assessment.
5. Job được xuất bản thành trang công khai có slug riêng.

### 4.3. Tiếp nhận và xử lý ứng viên

1. Ứng viên mở trang job, điền form, đồng ý chính sách dữ liệu và tải CV.
2. Hệ thống tạo/cập nhật candidate, tạo application và gửi email xác nhận.
3. Recruiter xem hồ sơ, bản tóm tắt AI và lịch sử ứng tuyển.
4. Recruiter chuyển application qua các stage hoặc từ chối với lý do.
5. Mọi lần chuyển stage, phân công và thay đổi trạng thái được lưu vào timeline.

### 4.4. Bài đánh giá

1. Recruiter tạo assessment từ ngân hàng câu hỏi hoặc AI gợi ý.
2. Assessment được gán vào job/application với thời hạn và số lần làm.
3. Candidate nhận magic link, xem hướng dẫn và làm bài trên trình duyệt.
4. Câu trắc nghiệm được chấm tự động; câu tự luận và tệp nộp được người có quyền chấm.
5. AI có thể đề xuất nhận xét/điểm theo rubric nhưng reviewer quyết định điểm cuối.

### 4.5. Phỏng vấn và scorecard

1. Recruiter tạo lịch phỏng vấn, người tham gia, múi giờ và link họp bên ngoài.
2. Hệ thống gửi lời mời và email nhắc lịch.
3. Interviewer hoàn thành scorecard theo competency/rubric.
4. Recruiter xem tổng hợp, các đánh giá còn thiếu và sự khác biệt giữa reviewer.
5. Recruiter hoặc Hiring Manager có thẩm quyền đưa khuyến nghị cuối cùng.

### 4.6. Đóng quy trình

1. Application được chuyển sang `hired`, `rejected` hoặc `withdrawn`.
2. Hệ thống yêu cầu lý do đối với trạng thái từ chối hoặc rút hồ sơ.
3. Candidate nhận email phù hợp theo template đã duyệt.
4. Job có thể được đóng khi đủ số lượng hoặc dừng tuyển.

## 5. Yêu cầu chức năng

### FR-01. Workspace và thành viên

- Tạo, cập nhật thông tin và cấu hình workspace.
- Mỗi tenant có trang **Workspace Settings** riêng, chỉ Owner/Admin được thay đổi cấu hình cấp workspace.
- Cho phép cá nhân hóa tên hiển thị, logo, màu thương hiệu, múi giờ, ngôn ngữ mặc định, định dạng ngày giờ và theme mặc định của workspace.
- Cho phép cấu hình nhận diện trang tuyển dụng, thông tin liên hệ, email sender/reply-to và các template mặc định của tenant.
- Có preview trước khi lưu thay đổi branding; thay đổi chỉ áp dụng trong tenant hiện tại và không ảnh hưởng tenant khác.
- Mời, kích hoạt, vô hiệu hóa thành viên và gán vai trò.
- Một email có thể tham gia nhiều tenant; phiên làm việc phải xác định tenant hiện tại.
- Không cho phép vô hiệu hóa Owner duy nhất khi chưa chuyển quyền sở hữu.

### FR-02. Quản lý client

- CRUD client, người liên hệ, ghi chú và trạng thái hoạt động.
- Gán recruiter, Hiring Manager và Interviewer theo client/job.
- Lọc job, application và báo cáo theo client.

### FR-03. Job, JD và competency

- Quản lý job ở trạng thái `draft`, `pending_approval`, `published`, `paused`, `closed`, `archived`.
- Lưu tiêu đề, mô tả, phòng ban, địa điểm, remote policy, employment type, headcount và khoảng lương tùy chọn.
- Xây dựng competency gồm tên, mô tả, trọng số và rubric theo cấp độ.
- Lưu version JD; chỉ version đã duyệt được xuất bản.
- Cho phép cấu hình pipeline riêng cho từng job từ template của tenant.

### FR-04. Trang tuyển dụng và application form

- Sinh trang công khai theo slug, có metadata phục vụ chia sẻ và SEO cơ bản.
- Form có trường chuẩn và câu hỏi tùy chỉnh; đánh dấu trường bắt buộc.
- Candidate phải xác nhận điều khoản xử lý dữ liệu trước khi gửi.
- Chống spam bằng rate limit và cơ chế challenge có thể bật khi cần.
- Không hiển thị job chưa xuất bản, đã đóng hoặc bị tạm dừng.

### FR-05. Candidate và talent pool

- Lưu thông tin liên hệ, kỹ năng, kinh nghiệm, nguồn hồ sơ, tag, CV và tệp liên quan.
- Một candidate có thể có nhiều application cho các job khác nhau.
- Phát hiện hồ sơ có khả năng trùng theo email/số điện thoại; chỉ gộp sau khi recruiter xác nhận.
- Tìm kiếm theo tên, email, kỹ năng, tag, client, job, stage và thời gian.
- Cho phép ứng viên yêu cầu truy cập, chỉnh sửa hoặc xóa dữ liệu theo chính sách lưu trữ.

### FR-06. Pipeline và application

- Mỗi application có một stage hiện tại, owner và lịch sử thay đổi.
- Pipeline mặc định gồm `applied`, `screening`, `assessment`, `interview`, `offer`, `hired` và trạng thái kết thúc `rejected`, `withdrawn`.
- Tenant có thể đổi tên, sắp xếp hoặc thêm stage trước khi job nhận application.
- Kiểm tra transition hợp lệ; thao tác đồng thời phải phát hiện version conflict.
- Hỗ trợ thao tác hàng loạt có giới hạn và ghi audit cho từng application bị ảnh hưởng.

### FR-07. Assessment và ngân hàng câu hỏi

- Hỗ trợ câu hỏi single choice, multiple choice, free text và file upload.
- Mỗi câu hỏi có competency, độ khó, điểm tối đa, đáp án/rubric và giải thích nội bộ.
- Assessment có hướng dẫn, tổng thời gian, deadline, số lần làm và ngưỡng đạt tùy chọn.
- Candidate có thể lưu nháp tự động; thời điểm nộp do server xác nhận.
- Không gửi đáp án hoặc rubric bí mật xuống client trước khi submission hoàn tất.
- Submission quá hạn chỉ được chấp nhận nếu recruiter gia hạn hoặc chính sách assessment cho phép.

### FR-08. Lịch phỏng vấn

- Tạo, đổi lịch, hủy interview; lưu thời gian chuẩn UTC và hiển thị theo múi giờ người dùng.
- Lưu loại phỏng vấn, người tham gia, link họp, hướng dẫn và ghi chú nội bộ.
- Cảnh báo lịch trùng của người phỏng vấn trong dữ liệu hệ thống.
- Gửi email khi tạo, đổi lịch, hủy và trước giờ phỏng vấn.
- MVP không tạo hoặc vận hành phòng video.

### FR-09. Scorecard và quyết định

- Tạo scorecard template gắn với competency và rubric của job.
- Interviewer chỉ xem scorecard và dữ liệu cần thiết cho nhiệm vụ.
- Hỗ trợ điểm, nhận xét, bằng chứng và khuyến nghị `strong_yes`, `yes`, `no`, `strong_no`.
- Scorecard đã submit là bất biến; chỉnh sửa phải tạo revision và audit event.
- Điểm tổng hợp phải hiển thị điểm theo reviewer và không che giấu bất đồng đánh giá.

### FR-10. AI hỗ trợ

- Gợi ý JD từ thông tin job và competency.
- Gợi ý competency, câu hỏi assessment, câu hỏi phỏng vấn và rubric.
- Trích xuất/tóm tắt CV, đối chiếu bằng chứng với tiêu chí job.
- Tóm tắt submission/scorecard và đề xuất danh sách ứng viên cần xem xét.
- Kết quả phải ghi provider, model, prompt version, thời điểm và trạng thái phê duyệt.
- Giao diện phải ghi rõ nội dung do AI tạo; người dùng có thể sửa, chấp nhận hoặc bỏ qua.
- Không dùng thuộc tính nhạy cảm hoặc suy đoán thuộc tính được bảo vệ để chấm/xếp hạng.
- Không tự động chuyển stage, từ chối hoặc tuyển ứng viên chỉ dựa trên kết quả AI.

### FR-11. Email và thông báo

- Template theo tenant cho xác nhận ứng tuyển, assessment, interview và quyết định.
- Job nền thực hiện gửi, retry có backoff và lưu trạng thái giao nhận ở mức hệ thống hỗ trợ.
- Không ghi token đầy đủ hoặc nội dung nhạy cảm vào log.
- Template gửi cho candidate phải có preview trước khi sử dụng.

### FR-12. Báo cáo MVP

- Dashboard số lượng application theo job, client, nguồn và stage.
- Thời gian trung bình ở từng stage và thời gian tuyển dụng.
- Tỷ lệ hoàn thành assessment/interview và tỷ lệ chuyển đổi pipeline.
- Cho phép xuất CSV theo quyền của người dùng; mọi lượt xuất phải được audit.

### FR-13. Audit và quản trị dữ liệu

- Lưu actor, tenant, action, resource, timestamp, request ID và thay đổi quan trọng.
- Audit event không được sửa qua API ứng dụng.
- Cấu hình retention cho hồ sơ bị từ chối và ứng viên không còn hoạt động.
- Xóa mềm đối với dữ liệu nghiệp vụ; xóa vĩnh viễn được thực hiện bằng job quản trị có audit.

### FR-14. Tìm kiếm nhanh toàn workspace

- Cung cấp tìm kiếm nhanh toàn workspace qua command palette, mở bằng nút trên header hoặc phím tắt `Cmd/Ctrl + K`.
- Tìm kiếm trên các resource mà người dùng có quyền xem, tối thiểu gồm client, job, candidate và application.
- Kết quả được giới hạn trong tenant hiện tại, nhóm theo loại resource và hiển thị thông tin ngữ cảnh như client, job hoặc stage.
- Hỗ trợ điều hướng hoàn toàn bằng bàn phím, trạng thái đang tải, không có kết quả và lỗi có thể thử lại.
- Search query được debounce, có giới hạn độ dài và số kết quả; không ghi nội dung tìm kiếm chứa dữ liệu cá nhân vào operational log.
- MVP dùng truy vấn/index của SQLite; interface search phải cho phép chuyển sang full-text search service khi quy mô yêu cầu.
- Người dùng chỉ được mở kết quả nếu vẫn còn quyền tại thời điểm truy cập; kết quả tìm kiếm không thay thế authorization check của resource API.

## 6. Quy tắc nghiệp vụ

- Email candidate được chuẩn hóa để hỗ trợ phát hiện trùng nhưng không tự động hợp nhất hồ sơ.
- Một candidate chỉ có một application đang hoạt động cho cùng một job, trừ khi Admin cho phép mở lại.
- Job phải có JD được duyệt, pipeline hợp lệ và application form trước khi xuất bản.
- Assessment đã có submission không được sửa nội dung; thay đổi phải tạo version mới.
- Tổng điểm assessment phải được tính từ version câu hỏi tại thời điểm giao bài.
- AI score chỉ là dữ liệu tham khảo, tách biệt với điểm cuối do reviewer phê duyệt.
- Mọi timestamp lưu ở UTC; múi giờ hiển thị lấy từ hồ sơ người dùng hoặc trình duyệt.
- Dữ liệu từ tenant này không được dùng làm ngữ cảnh AI cho tenant khác.

## 7. Yêu cầu phi chức năng

### 7.1. Bảo mật và quyền riêng tư

- Bắt buộc HTTPS ở môi trường production.
- Session dùng cookie `HttpOnly`, `Secure`, `SameSite`; các request thay đổi dữ liệu phải chống CSRF.
- Mật khẩu được băm bằng Argon2id với tham số có thể nâng cấp.
- Magic-link token có entropy đủ mạnh, lưu dạng hash, dùng một lần, có mục đích và thời hạn cụ thể.
- Rate limit đăng nhập, yêu cầu magic link, public application và upload.
- Secret chỉ lấy từ environment/secret store, không commit vào source code.
- Tệp tải lên được xác minh MIME/extension, giới hạn kích thước và đi qua adapter quét mã độc.
- CV và tệp riêng tư chỉ được tải qua endpoint có kiểm tra quyền hoặc URL ký ngắn hạn.
- Log phải che email, token, CV, câu trả lời và dữ liệu cá nhân không cần thiết.
- Tích hợp AI phải cho phép cấu hình không gửi dữ liệu nhạy cảm và hỗ trợ redaction trước khi gọi provider.

### 7.2. Hiệu năng và khả năng mở rộng

- API đọc thông thường hướng tới p95 dưới 500 ms ở tải MVP, không tính AI, email và xử lý tệp.
- Các tác vụ trên 2 giây phải chuyển sang background job khi có thể.
- Danh sách lớn phải phân trang; không tải toàn bộ CV hoặc application vào bộ nhớ.
- SQLite chạy WAL, bật busy timeout, transaction ngắn và chỉ có một application replica ghi trong MVP.
- Thiết kế repository/query không phụ thuộc hành vi riêng của SQLite để hỗ trợ migration sau này.

### 7.3. Khả dụng và phục hồi

- Có endpoint liveness và readiness.
- Job nền phải idempotent và retry an toàn; job thất bại nhiều lần chuyển vào dead-letter state để xử lý.
- Backup database và file storage hằng ngày; quy trình restore phải được kiểm thử định kỳ.
- Mục tiêu MVP: RPO tối đa 24 giờ và RTO tối đa 4 giờ.
- Deploy phải hỗ trợ rollback về image trước đó; database migration phải được kiểm tra tương thích rollback hoặc có runbook phục hồi.

### 7.4. Trải nghiệm và accessibility

- Responsive cho desktop và mobile web; giao diện nghiệp vụ tối ưu cho desktop.
- Sử dụng shadcn/ui làm nền tảng component và Lucide Icons làm bộ icon thống nhất; icon chỉ mang tính trang trí phải ẩn khỏi screen reader, icon action phải có accessible name/tooltip phù hợp.
- Hỗ trợ ba lựa chọn theme `light`, `dark` và `system`; mặc định theo hệ điều hành, lưu preference của người dùng và tránh nháy sai theme khi tải trang.
- Màu tùy biến của workspace phải được ánh xạ qua design tokens/CSS variables và duy trì độ tương phản ở cả light mode lẫn dark mode.
- App shell nhất quán gồm sidebar, header, workspace switcher, global search và user menu; trang Workspace Settings nằm trong navigation quản trị.
- Form hỗ trợ bàn phím, focus state, label, thông báo lỗi rõ ràng và contrast phù hợp WCAG 2.1 AA ở các luồng chính.
- Không biểu đạt trạng thái chỉ bằng màu sắc.
- Hiển thị loading, empty, error và retry state nhất quán.

### 7.5. Quan sát hệ thống

- Structured log kèm request ID, tenant ID đã làm mờ, actor ID và latency.
- Metrics tối thiểu: request/error/latency, queue depth, job failure, email failure và AI latency/error/cost usage.
- Audit log tách khỏi operational log.
- Cảnh báo cho lỗi API tăng cao, backup thất bại, dung lượng thấp và hàng đợi bị nghẽn.

## 8. Mô hình dữ liệu mức cao

| Entity | Mục đích |
|---|---|
| Tenant | Workspace của agency và cấu hình chung |
| TenantSettings | Branding, locale, timezone, theme mặc định và cấu hình riêng của workspace |
| Client | Khách hàng doanh nghiệp thuộc agency |
| User | Danh tính nhân sự nội bộ |
| Membership | Quan hệ user–tenant, vai trò và trạng thái |
| Assignment | Phân công user vào client, job hoặc interview |
| Job | Vị trí/chiến dịch tuyển dụng |
| JobDescriptionVersion | Phiên bản JD và trạng thái duyệt |
| Competency | Tiêu chí năng lực và rubric |
| Candidate | Hồ sơ con người trong talent pool |
| Application | Quan hệ candidate–job và trạng thái quy trình |
| PipelineStage | Stage được cấu hình cho job |
| ApplicationEvent | Timeline và lịch sử chuyển stage |
| Assessment | Đề bài có version và chính sách làm bài |
| Question | Câu hỏi, đáp án hoặc rubric |
| AssessmentInvitation | Lời mời và quyền truy cập của candidate |
| Submission | Câu trả lời, thời gian và điểm cuối |
| Interview | Lịch, người tham gia và link họp |
| Scorecard | Đánh giá có revision của interviewer |
| AIArtifact | Input reference, output, provider và trạng thái duyệt |
| FileAsset | Metadata tệp và storage key riêng tư |
| Notification | Email/thông báo và trạng thái gửi |
| AuditEvent | Nhật ký hành động bất biến |

Các bảng nghiệp vụ phải có ID không tuần tự có thể công khai, `tenant_id`, `created_at`, `updated_at` và version hoặc cơ chế optimistic locking khi có nguy cơ cập nhật đồng thời. Khóa ngoại và unique index phải bao gồm tenant khi cần để ngăn liên kết chéo tenant.

## 9. API và giao tiếp

### 9.1. Quy ước API

- REST JSON dưới prefix `/api/v1` và được mô tả bằng OpenAPI.
- ID public dùng UUID/ULID; không dùng ID tăng dần trong URL công khai.
- Response lỗi có cấu trúc thống nhất gồm `code`, `message`, `details` và `request_id`.
- Endpoint danh sách hỗ trợ phân trang, sort và filter theo whitelist.
- Request tạo background job trả về resource/job ID và trạng thái xử lý.
- Các endpoint cập nhật dữ liệu dễ xung đột dùng version/ETag hoặc trường revision.

### 9.2. Nhóm endpoint dự kiến

- `/auth`, `/sessions`, `/invitations`, `/memberships`.
- `/workspace/settings`, `/users/me/preferences`, `/search`.
- `/clients`, `/jobs`, `/jobs/{id}/competencies`, `/jobs/{id}/pipeline`.
- `/candidates`, `/applications`, `/applications/{id}/events`.
- `/assessments`, `/assessment-invitations`, `/submissions`.
- `/interviews`, `/scorecards`.
- `/ai-artifacts`, `/files`, `/notifications`, `/audit-events`, `/reports`.
- Public API tách dưới `/api/v1/public/jobs/{slug}` và các endpoint ứng tuyển liên quan.
- Candidate API yêu cầu magic token theo đúng purpose; không tái sử dụng session nội bộ.

### 9.3. Tích hợp qua adapter

- `AIProvider`: structured generation, timeout, usage và provider metadata.
- `MailProvider`: gửi email text/HTML và theo dõi trạng thái cơ bản.
- `ObjectStorage`: upload, download, delete và signed URL.
- `MalwareScanner`: quét tệp; có implementation no-op chỉ cho local development.
- Các adapter job board, calendar, video và HRIS được dành cho roadmap, chưa triển khai trong MVP.

## 10. Kiến trúc hệ thống

### 10.1. Kiến trúc ứng dụng

- Modular monolith gồm các module: Identity, Tenant, Client, Recruitment, Assessment, Interview, AI, Notification, File và Audit/Reporting.
- Backend Go cung cấp REST API, chạy worker nền và phục vụ frontend đã build hoặc frontend được reverse proxy riêng.
- Domain/service layer chứa quy tắc nghiệp vụ; transport không truy cập database trực tiếp.
- Repository layer cô lập truy vấn và transaction để hỗ trợ thay database.
- Sự kiện nội bộ ghi vào database/outbox trong cùng transaction; worker xử lý email, AI và tác vụ hậu kỳ.

### 10.2. Triển khai MVP

- Docker Compose trên một VPS Linux.
- Reverse proxy kết thúc TLS và chuyển tiếp request đến ứng dụng.
- Một application container chạy API; worker có thể chạy cùng binary với mode riêng.
- SQLite đặt trên persistent volume chỉ được một application deployment ghi.
- File dùng filesystem volume trong cấu hình tối giản hoặc MinIO qua S3-compatible adapter.
- Backup được đẩy đến storage tách khỏi VPS production.

## 11. Tech stack

### 11.1. Backend

- Go, pin theo stable version tại thời điểm khởi tạo.
- HTTP router: `chi`.
- API contract: OpenAPI; generate client/type khi phù hợp.
- Database access: `database/sql` + `sqlc` để có truy vấn type-safe.
- Migration: công cụ migration có version, chạy tách biệt trước khi ứng dụng khởi động.
- Validation tại API boundary và validation nghiệp vụ tại service/domain layer.
- Logging: structured logging với `log/slog`.
- Password hashing: Argon2id.
- Testing: `go test`, repository integration test với SQLite thật trong thư mục tạm.

### 11.2. Frontend

- React + TypeScript + Vite.
- Routing: React Router.
- Server state: TanStack Query.
- Form: React Hook Form + Zod.
- Styling và design tokens: Tailwind CSS.
- Component system: shadcn/ui, tùy biến thông qua CSS variables theo branding của workspace.
- Icons: Lucide Icons; không trộn nhiều icon library trong giao diện MVP.
- Theme: light/dark/system mode, lưu user preference và hỗ trợ server-provided workspace defaults.
- Unit/component test: Vitest + React Testing Library.
- End-to-end test: Playwright.

### 11.3. Dữ liệu và hạ tầng

- Database MVP: SQLite3 ở WAL mode.
- Đường nâng cấp: Turso/libSQL khi cần distributed read hoặc PostgreSQL khi cần nhiều writer và truy vấn/report phức tạp.
- File storage: S3-compatible adapter; MinIO/filesystem cho MVP tùy môi trường.
- Background jobs: database-backed queue/outbox, không yêu cầu Redis trong MVP.
- Email: SMTP adapter.
- AI: provider-agnostic adapter với một provider tương thích OpenAI được cấu hình cho MVP.
- Container: Docker, Docker Compose và reverse proxy hỗ trợ TLS.
- CI: lint, type check, unit test, integration test, frontend build và kiểm tra migration.

### 11.4. Nguyên tắc chọn dependency

- Pin phiên bản bằng lockfile/module file và cập nhật theo chu kỳ.
- Ưu tiên thư viện nhỏ, được duy trì tốt, không che giấu domain logic.
- Không đưa Redis, message broker, Kubernetes hoặc microservice vào MVP nếu chưa có bằng chứng tải/vận hành yêu cầu.
- Mọi provider bên ngoài phải đứng sau interface để có thể thay thế và test bằng fake implementation.

## 12. Kiểm thử và tiêu chí nghiệm thu

### 12.0. Tổ chức mã kiểm thử

- Toàn bộ test case phải nằm trong một thư mục gốc `tests/`, tách khỏi backend và frontend source code; không đặt file `*_test.go`, `*.test.ts(x)` hoặc `*.spec.ts(x)` cạnh code nghiệp vụ.
- Cấu trúc tối thiểu gồm `tests/backend/unit`, `tests/backend/integration`, `tests/frontend/unit`, `tests/frontend/component`, `tests/e2e`, `tests/security`, `tests/performance`, `tests/fixtures` và `tests/helpers`.
- Test backend sử dụng public/package API và test doubles qua interface; không làm lộ domain internals chỉ để phục vụ test.
- Fixture, factory, mock/fake và test data builder dùng chung phải nằm trong `tests/fixtures` hoặc `tests/helpers`, không trộn vào production package.
- Cấu hình runner được phép nằm trong `tests/config`; CI phải chạy được từng test suite độc lập và chạy toàn bộ qua một lệnh chuẩn.

### 12.1. Unit test

- Quyền theo role, assignment và tenant.
- Transition pipeline và trạng thái kết thúc.
- Versioning assessment/JD/scorecard.
- Tính điểm, deadline, số lần làm và optimistic locking.
- Magic token: đúng purpose, hết hạn, dùng lại và revoke.
- Chính sách AI không được tự động quyết định.
- Search luôn áp dụng tenant scope và permission filter cho từng loại resource.
- Workspace settings chỉ chấp nhận giá trị branding/theme hợp lệ và chỉ người có quyền mới cập nhật được.

### 12.2. Integration test

- Tenant A không thể đọc/sửa tài nguyên của Tenant B dù biết ID.
- Transaction tạo application và application event nhất quán.
- Job nền idempotent, retry đúng và không gửi email trùng.
- Upload/download tệp thực thi đúng quyền và trạng thái quét.
- Migration chạy thành công trên database mới và database từ version trước.

### 12.3. End-to-end test

1. Owner tạo client, mời recruiter và phân quyền.
2. Recruiter tạo job, JD, competency, pipeline và xuất bản.
3. Candidate ứng tuyển, nhận magic link và hoàn tất assessment.
4. Recruiter chấm bài, chuyển stage và tạo lịch interview.
5. Interviewer hoàn tất scorecard; recruiter đưa ra quyết định.
6. Candidate nhận email kết quả phù hợp.
7. Người không có quyền bị từ chối ở cả UI và API.
8. Người dùng mở global search bằng `Cmd/Ctrl + K`, tìm đúng resource trong workspace và điều hướng bằng bàn phím.
9. Owner cập nhật branding/theme trong Workspace Settings; giao diện áp dụng đúng ở light/dark mode và không ảnh hưởng tenant khác.

### 12.4. Trường hợp lỗi bắt buộc

- Job đã đóng, slug không tồn tại hoặc application trùng.
- Magic link sai, hết hạn, đã dùng hoặc không đúng mục đích.
- Tệp sai định dạng, quá dung lượng, quét thất bại hoặc bị đánh dấu nguy hiểm.
- Assessment quá hạn, mất kết nối khi autosave và hai tab cùng submit.
- Hai recruiter cùng chuyển stage/cập nhật một application.
- AI timeout, rate limit, output sai schema hoặc provider bị vô hiệu hóa.
- Email thất bại, worker restart và job bị retry.
- SQLite busy, hết dung lượng và backup/restore thất bại.
- Search query rỗng/quá dài, không có kết quả, resource vừa bị xóa hoặc người dùng vừa mất quyền truy cập.
- Logo/màu branding không hợp lệ, lỗi lưu settings và preference theme không còn khả dụng.

### 12.5. Definition of Done cho MVP

- Các luồng end-to-end chính chạy thành công trên môi trường staging giống production.
- Không còn lỗi bảo mật mức critical/high đã biết.
- Phân quyền và tenant isolation có automated tests.
- Backup và restore database/file đã được chạy thử.
- AI có fallback thủ công và nhãn cảnh báo rõ ràng.
- Có tài liệu triển khai, rollback, cấu hình secret và xử lý job thất bại.

## 13. Roadmap sau MVP

### Phase 2 — Tích hợp và tự động hóa

- Google/Microsoft Calendar, email inbound và job board adapters.
- Rule-based workflow, template pipeline và reporting nâng cao.
- Candidate portal có tài khoản tùy chọn.
- Billing, plan/quota và self-service tenant onboarding.

### Phase 3 — Phỏng vấn trực tuyến và AI nâng cao

- Video interview native dựa trên WebRTC và SFU mã nguồn mở như LiveKit/Jitsi.
- Ghi âm/ghi hình có consent, transcription và AI-assisted interview summary.
- AI interview assistant hoặc asynchronous interview với chính sách minh bạch và kiểm duyệt.
- Evaluation framework để đo chất lượng, bias, drift và chi phí AI.

### Phase 4 — Quy mô doanh nghiệp

- PostgreSQL/cloud database, horizontal scaling và managed object storage.
- SSO/SAML, SCIM, custom role, compliance export và retention nâng cao.
- HRIS/CRM integration, webhook và public partner API.
- Multi-region khi có yêu cầu pháp lý hoặc tải thực tế.

## 14. Giả định và quyết định đã chốt

- Sản phẩm MVP phục vụ agency tuyển dụng; agency là tenant và client nằm trong tenant.
- Ứng viên dùng magic link, không cần tạo mật khẩu.
- Nền tảng tự host trang tuyển dụng, form ứng tuyển, assessment và quy trình quản lý.
- MVP quản lý lịch và link cuộc họp bên ngoài, chưa cung cấp video call native.
- AI là provider-agnostic, chỉ hỗ trợ và luôn cần con người phê duyệt.
- Hệ thống triển khai bằng Docker trên một VPS theo kiến trúc modular monolith.
- SQLite là database MVP; thiết kế phải giữ đường chuyển sang Turso/libSQL hoặc PostgreSQL.
- UI ban đầu là web responsive; phiên bản dependency cụ thể được pin theo stable release tại thời điểm khởi tạo dự án.
- UI dùng shadcn/ui và Lucide Icons, hỗ trợ light/dark/system mode, global workspace search và trang settings cá nhân hóa riêng cho mỗi tenant.
