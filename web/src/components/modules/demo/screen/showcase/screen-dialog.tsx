import { X } from "lucide-react";
import { useEffect } from "react";
import { createPortal } from "react-dom";

import { cn } from "#/lib/utils";
import "./screen-dialog.css";

export type ScreenDialogVariant = "detail" | "timeline" | "dispatch";

export type ScreenDialogEvent = {
	time: string;
	street: string;
	event: string;
	status: string;
};

const DIALOG_VARIANTS: Array<{ key: ScreenDialogVariant; label: string; eyebrow: string }> = [
	{ key: "detail", label: "事件详情", eyebrow: "EVENT DETAIL" },
	{ key: "timeline", label: "处置流程", eyebrow: "DISPOSAL TIMELINE" },
	{ key: "dispatch", label: "指挥调度", eyebrow: "COMMAND DISPATCH" },
];

const DETAIL_FIELDS = [
	{ label: "上报时间", key: "time" },
	{ label: "所属街镇", key: "street" },
	{ label: "事件类型", key: "event" },
	{ label: "当前状态", key: "status" },
	{ label: "详细地址", key: "address" },
	{ label: "责任网格", key: "grid" },
	{ label: "紧急程度", key: "level" },
	{ label: "来源渠道", key: "source" },
] as const;

function dialogEventFields(event: ScreenDialogEvent) {
	return {
		time: `2026-12-25 ${event.time}`,
		street: event.street,
		event: event.event,
		status: event.status,
		address: `${event.street} · ${event.event}重点点位`,
		grid: `${event.street}第 03 责任网格`,
		level: event.event.includes("消防") || event.event.includes("电梯") ? "紧急" : "一般",
		source: "12345 热线 / 网格巡查",
	};
}

export function ScreenDialog({
	open,
	event,
	variant,
	onVariantChange,
	onClose,
}: {
	open: boolean;
	event: ScreenDialogEvent | null;
	variant: ScreenDialogVariant;
	onVariantChange: (variant: ScreenDialogVariant) => void;
	onClose: () => void;
}) {
	useEffect(() => {
		if (!open) return;
		const onKeyDown = (keyboardEvent: KeyboardEvent) => {
			if (keyboardEvent.key === "Escape") onClose();
		};
		const previousOverflow = document.body.style.overflow;
		document.body.style.overflow = "hidden";
		window.addEventListener("keydown", onKeyDown);
		return () => {
			document.body.style.overflow = previousOverflow;
			window.removeEventListener("keydown", onKeyDown);
		};
	}, [open, onClose]);

	if (!open || !event) return null;
	const fields = dialogEventFields(event);
	const activeVariant = DIALOG_VARIANTS.find((item) => item.key === variant) ?? DIALOG_VARIANTS[0];
	const eventId = `MH-20261225-${event.time.replace(":", "")}`;

	return createPortal(
		// biome-ignore lint/a11y/noStaticElementInteractions: 点击遮罩关闭是大屏弹窗交互
		<div className="screen-dialog-backdrop" onMouseDown={onClose}>
			<section
				className="screen-dialog"
				role="dialog"
				aria-modal="true"
				aria-label={`事件弹窗：${event.event}`}
				onMouseDown={(mouseEvent) => mouseEvent.stopPropagation()}
			>
				<header className="screen-dialog-head">
					<div className="screen-dialog-heading">
						<span className="screen-dialog-eyebrow">
							{activeVariant.eyebrow} · {event.street}
						</span>
						<h2>{event.event}</h2>
					</div>
					<div className="screen-dialog-tabs" role="tablist" aria-label="弹窗样式">
						{DIALOG_VARIANTS.map((item) => (
							<button
								key={item.key}
								type="button"
								role="tab"
								aria-selected={variant === item.key}
								className={cn("screen-dialog-tab", variant === item.key && "is-active")}
								onClick={() => onVariantChange(item.key)}
							>
								{item.label}
							</button>
						))}
					</div>
					<button type="button" className="screen-dialog-close" aria-label="关闭弹窗" onClick={onClose}>
						<X aria-hidden="true" />
					</button>
				</header>

				<div className={cn("screen-dialog-body", `screen-dialog-${variant}`)}>
					{variant === "detail" ? (
						<>
							<div className="screen-dialog-grid">
								{DETAIL_FIELDS.map((field) => (
									<div key={field.label} className="screen-dialog-field">
										<span>{field.label}</span>
										<strong>{fields[field.key]}</strong>
									</div>
								))}
							</div>
							<div className="screen-dialog-section">
								<span className="screen-dialog-section-title">事件描述</span>
								<p>
									{fields.time} 接到 {event.street}「{event.event}」事件上报，平台已受理并派发至街镇城运中心，
									当前状态为「{event.status}」。责任网格已同步核查现场情况，请按处置时限完成闭环。
								</p>
							</div>
							<div className="screen-dialog-tags">
								<span>12345 热线</span>
								<span>网格巡查</span>
								<span>重点点位</span>
								<span>{fields.level}</span>
							</div>
						</>
					) : null}

					{variant === "timeline" ? (
						<div className="screen-dialog-split">
							<div className="screen-dialog-timeline-list">
								{[
									{
										time: event.time,
										title: "事件上报",
										desc: `${event.street}巡查员上报「${event.event}」`,
										state: "done",
									},
									{ time: "09:44", title: "平台受理", desc: "12345 平台受理并生成处置工单", state: "done" },
									{ time: "09:48", title: "街镇派单", desc: "派发至责任网格与联动处置单位", state: "done" },
									{ time: "09:56", title: "现场处置", desc: "处置人员到场核查并反馈现场情况", state: "active" },
									{ time: "10:12", title: "复核办结", desc: "待街镇复核后归档", state: "pending" },
								].map((step) => (
									<div key={step.title} className={cn("screen-dialog-step", `is-${step.state}`)}>
										<span className="screen-dialog-step-time">{step.time}</span>
										<i className="screen-dialog-step-dot" />
										<div>
											<strong>{step.title}</strong>
											<p>{step.desc}</p>
										</div>
									</div>
								))}
							</div>
							<aside className="screen-dialog-summary">
								<span className="screen-dialog-section-title">处置摘要</span>
								<div>
									<span>当前状态</span>
									<strong>{event.status}</strong>
								</div>
								<div>
									<span>处置时长</span>
									<strong>30 分钟</strong>
								</div>
								<div>
									<span>流转节点</span>
									<strong>4 / 5</strong>
								</div>
								<p>剩余时限 2 小时 15 分钟，请及时完成现场反馈与办结复核。</p>
							</aside>
						</div>
					) : null}

					{variant === "dispatch" ? (
						<div className="screen-dialog-dispatch-grid">
							<div className="screen-dialog-section">
								<span className="screen-dialog-section-title">联动单位</span>
								<div className="screen-dialog-units">
									{[
										{ name: "街镇城运中心", status: "在线", detail: "负责统筹派单" },
										{ name: "城管执法中队", status: "已到场", detail: "现场核查处置" },
										{ name: "环卫作业公司", status: "处置中", detail: "预计 10 分钟" },
										{ name: "社区网格员", status: "跟进中", detail: "2 人现场协助" },
									].map((unit) => (
										<div key={unit.name} className="screen-dialog-unit">
											<i className="scenario-dot is-ok" />
											<strong>{unit.name}</strong>
											<span>{unit.detail}</span>
											<em>{unit.status}</em>
										</div>
									))}
								</div>
							</div>
							<div className="screen-dialog-section">
								<span className="screen-dialog-section-title">调度资源</span>
								<div className="screen-dialog-resources">
									<div>
										<span>处置人员</span>
										<strong>6 人</strong>
									</div>
									<div>
										<span>作业车辆</span>
										<strong>2 辆</strong>
									</div>
									<div>
										<span>应急物资</span>
										<strong>3 项</strong>
									</div>
								</div>
								<div className="screen-dialog-orders">
									<p>1. 15 分钟内完成现场围挡与安全提示。</p>
									<p>2. 城管中队核查并反馈整改前后对比。</p>
									<p>3. 处置完成后由街镇城运中心复核归档。</p>
								</div>
							</div>
						</div>
					) : null}
				</div>

				<footer className="screen-dialog-foot">
					<span className="screen-dialog-foot-status">
						<i className="scenario-dot is-ok is-pulse" />
						当前状态：{event.status}
					</span>
					<span>事件编号：{eventId}</span>
					<button type="button" className="screen-dialog-foot-close" onClick={onClose}>
						关闭
					</button>
				</footer>
			</section>
		</div>,
		document.body,
	);
}
