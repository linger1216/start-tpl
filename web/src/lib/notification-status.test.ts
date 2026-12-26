import assert from "node:assert/strict";
import test from "node:test";
import { channelLabel, deliveryStatusLabel, isChannel } from "./notification-status.ts";

test("投递状态与渠道中文名兜底原样返回", () => {
	assert.equal(deliveryStatusLabel("pending"), "等待投递");
	assert.equal(deliveryStatusLabel("processing"), "投递中");
	assert.equal(deliveryStatusLabel("sent"), "已发送");
	assert.equal(deliveryStatusLabel("failed"), "投递失败");
	assert.equal(deliveryStatusLabel("cancelled"), "已取消");
	assert.equal(deliveryStatusLabel("retired"), "retired");
	assert.equal(channelLabel("in_app"), "站内");
	assert.equal(channelLabel("sms"), "短信");
	assert.equal(channelLabel("email"), "邮件");
	assert.equal(channelLabel("fax"), "fax");
});

test("渠道判定只认白名单", () => {
	for (const channel of ["in_app", "sms", "email"]) {
		assert.equal(isChannel(channel), true);
	}
	for (const bad of ["IN_APP", "", null, undefined, 1, {}]) {
		assert.equal(isChannel(bad), false, String(bad));
	}
});
