import { resolve } from "node:path";
import { pathToFileURL } from "node:url";
import { db, dmPool } from "../web/src/db/index.ts";
import {
	type DeliveryProvider,
	defaultDeliveryProviders,
	processNotificationDeliveries,
} from "../web/src/lib/notification-delivery.ts";
import { consoleSmsProvider } from "../web/src/lib/sms-console-provider.ts";

const onDisconnect = () => process.exit(1);
if (process.connected) process.once("disconnect", onDisconnect);

try {
	const providers = { ...defaultDeliveryProviders };
	if (process.env.SMS_PROVIDER === "console") providers.sms = consoleSmsProvider;
	for (const [channel, envName] of [
		["sms", "SMS_PROVIDER_MODULE"],
		["email", "EMAIL_PROVIDER_MODULE"],
	] as const) {
		const modulePath = process.env[envName]?.trim();
		if (!modulePath) continue;
		const module: { default?: DeliveryProvider } = await import(pathToFileURL(resolve(modulePath)).href);
		if (!module.default || typeof module.default.name !== "string" || typeof module.default.send !== "function") {
			throw new Error(`${envName} 必须默认导出 { name, send }`);
		}
		providers[channel] = module.default;
	}
	// 每轮取一小批:单条一轮会把吞吐钉在 12 条/分钟(Worker 每 5 秒起一次本进程)。
	// 50 是 `processNotificationDeliveries` 的默认上限;取 20 是兼顾单轮耗时与积压消化速度。
	await processNotificationDeliveries(providers, 20);
} catch (error) {
	console.error(error instanceof Error ? error.message : String(error));
	process.exitCode = 1;
} finally {
	if (dmPool) await dmPool.close();
	else await db.$client.end();
	if (process.connected) {
		process.off("disconnect", onDisconnect);
		process.disconnect();
	}
}
