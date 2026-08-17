# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

证据上传接口的 HTTP 状态码有一处不对，麻烦修一下。

复现步骤：
1. `POST /api/clues` 登记两条不同违法类型的线索，得到两个案卷 A 和 B；
2. `POST /api/cases/{A}/investigate`，再 `POST /api/cases/{A}/inspections` 在 A 上建一份勘验笔录，记下返回的 id；
3. `POST /api/cases/{B}/evidence`，把 inspection_id 填成第 2 步那个属于 A 的笔录 id。

实际结果：第 3 步返回 `500 Internal Server Error`，响应体 `{"error":"evidence must be linked to an inspection record: inspection does not belong to this case"}`。

期望结果：这是业务冲突，不是服务器内部错误，应该返回 `409 Conflict`。同一组校验里的其他分支都是对的——inspection_id 留空返回 409，inspection_id 根本不存在返回 404，只有“笔录属于别的案卷”这一种情况掉到了 500。

请修复，并保证现有测试全绿。

## 含 Bug 版本

- 仓库：11DingKing/go-ecfc00-t016-03
- 仓库地址：https://github.com/11DingKing/go-ecfc00-t016-03.git
- parent SHA：62ed7f65af2ffabe956eea638c7cbb8c396d4c73

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-ecfc00-t016-03.git bug-repro
cd bug-repro
git checkout --detach 62ed7f65af2ffabe956eea638c7cbb8c396d4c73
go test -run "^TestHandler_EvidenceFromAnotherCaseInspectionReturnsConflict$" -count=1 ./internal/transport/
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -run "^TestHandler_EvidenceFromAnotherCaseInspectionReturnsConflict$" -count=1 ./internal/transport/
--- FAIL: TestHandler_EvidenceFromAnotherCaseInspectionReturnsConflict (0.02s)
    http_test.go:124: expected 409 when the inspection belongs to another case, got 500 body={"error":"evidence must be linked to an inspection record: inspection does not belong to this case"}
FAIL
FAIL	hualong-pecms/internal/transport	0.102s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -run "^TestHandler_EvidenceFromAnotherCaseInspectionReturnsConflict$" -count=1 ./internal/transport/
--- FAIL: TestHandler_EvidenceFromAnotherCaseInspectionReturnsConflict (0.00s)
    http_test.go:124: expected 409 when the inspection belongs to another case, got 500 body={"error":"evidence must be linked to an inspection record: inspection does not belong to this case"}
FAIL
FAIL	hualong-pecms/internal/transport	0.005s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

完成标准（bugfix）：
1. 定向验证从红到绿：跨案卷关联勘验笔录上传证据时，HTTP 返回 409 Conflict；
2. 对照分支行为不变：inspection_id 不存在仍返回 404，其余状态码映射不受影响；
3. 全量回归 go test -timeout=300s -count=1 ./... 全绿，gofmt -l . 为空，go build ./... 与 go vet ./... exit=0；
4. 双架构 linux/amd64 与 linux/arm64 结论一致。

全量回归范围：go test ./...（全部 5 个包，无外部服务依赖，不收敛）。
