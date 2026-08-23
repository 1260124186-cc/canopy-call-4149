# 修复前故障复现

验证命令：`go test ./internal/api -run TestListRejectsInvalidSite -count=1`

非法站点代码应返回400，当前返回200空数组。
