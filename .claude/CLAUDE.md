## Graphify
Khi `graphify-out/graph.json` tồn tại, chạy `graphify query "<câu hỏi>"` trước khi Grep/Read để hỏi về codebase. Sau khi sửa code chạy `graphify update .`. Mọi subagent khám phá code phải nhận quy tắc này trong prompt.

## Context Guards
- Không Read nguyên file `*.log` hay `graphify-out/graph.json`; chỉ xem 50 dòng cuối.
- Không chạy `git diff`/`git status` không có đường dẫn cụ thể.
- Dùng Playwright MCP để kiểm tra UI; ưu tiên `browser_snapshot` hơn screenshot.

## Architecture
(Điền mô tả kiến trúc và lệnh verify của project này.)
