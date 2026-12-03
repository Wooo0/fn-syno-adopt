package adopt

import (
	"strings"
	"testing"
)

// 真机 2026-12-04：/vol2、/vol4 上的共享文件夹在飞牛「应用 → 访问权限」里
// 一律显示"文件权限被删除"，而同机的 /vol6 正常。
//
// 根因不是权限，是这两个卷重启后由本工具的 dm-linear unit 重挂时丢了 trimacl：
// unit 的 ExecStartPost 早期写死 `rw,noatime,space_cache=v2`，缺 trimacl，
// 且没加载 trimafs2 → `system.trim_acl` xattr 读不到（Operation not supported）
// → 飞牛判定授权已失效。接管当场是正常的（走的是 wantOpts），所以只有重启后复发。
//
// 这个测试钉住三件事，任何一条丢了都会让同样的问题重现。
func TestDMUnitKeepsTrimacl(t *testing.T) {
	u := dmUnitContent("/dev/md2", "trim_5084ea63_60d32535_d0732154_8b167f25-0", "/vol2")

	// 1. 全新挂载路径必须带 trimacl
	if !strings.Contains(u, "rw,noatime,trimacl,space_cache=v2") {
		t.Error("unit 的挂载参数缺少 trimacl：重启后该卷的应用授权会被判为已删除")
	}
	// 2. 必须先加载模块，否则带 trimacl 挂载必然失败
	if !strings.Contains(u, "modprobe trimafs2") {
		t.Error("unit 未加载 trimafs2：带 trimacl 的挂载会失败")
	}
	// 3. 已挂载分支要补 trimacl（飞牛抢在 unit 之前挂载的情况）
	if !strings.Contains(u, "remount,trimacl") {
		t.Error("unit 缺少 remount,trimacl 分支：飞牛先挂载时无法补回 trimacl")
	}
	// 4. 降级兜底要保留，模块异常时至少保证 /volN 能挂上，不能开机断服务
	if !strings.Contains(u, "mount -o rw,noatime,space_cache=v2 /dev/mapper/") {
		t.Error("缺少无 trimacl 的降级挂载兜底：模块异常时会导致开机后 /volN 缺失")
	}
	// 5. 占位符替换正确
	if !strings.Contains(u, "/dev/md2") || !strings.Contains(u, "/vol2") {
		t.Error("设备或挂载点未正确写入 unit")
	}
}
