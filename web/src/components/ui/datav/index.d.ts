import type { ComponentType, CSSProperties, MouseEvent, ReactNode } from "react";

export type DataVComponentProps = {
	className?: string;
	style?: CSSProperties;
	children?: ReactNode;
	color?: string[];
	backgroundColor?: string;
	reverse?: boolean;
	config?: Record<string, unknown>;
	option?: Record<string, unknown>;
	dev?: boolean;
	onClick?: (event: MouseEvent<HTMLElement>) => void;
	onMouseOver?: () => void;
	[key: string]: unknown;
};

export type DataVComponent = ComponentType<DataVComponentProps>;

export const FullScreenContainer: DataVComponent;
export const Loading: DataVComponent;
export const BorderBox1: DataVComponent;
export const BorderBox2: DataVComponent;
export const BorderBox3: DataVComponent;
export const BorderBox4: DataVComponent;
export const BorderBox5: DataVComponent;
export const BorderBox6: DataVComponent;
export const BorderBox7: DataVComponent;
export const BorderBox8: DataVComponent;
export const BorderBox9: DataVComponent;
export const BorderBox10: DataVComponent;
export const BorderBox11: DataVComponent;
export const BorderBox12: DataVComponent;
export const BorderBox13: DataVComponent;
export const Decoration1: DataVComponent;
export const Decoration2: DataVComponent;
export const Decoration3: DataVComponent;
export const Decoration4: DataVComponent;
export const Decoration5: DataVComponent;
export const Decoration6: DataVComponent;
export const Decoration7: DataVComponent;
export const Decoration8: DataVComponent;
export const Decoration9: DataVComponent;
export const Decoration10: DataVComponent;
export const Decoration11: DataVComponent;
export const Decoration12: DataVComponent;
export const Charts: DataVComponent;
export const DigitalFlop: DataVComponent;
export const ActiveRingChart: DataVComponent;
export const CapsuleChart: DataVComponent;
export const WaterLevelPond: DataVComponent;
export const PercentPond: DataVComponent;
export const FlylineChart: DataVComponent;
export const FlylineChartEnhanced: DataVComponent;
export const ConicalColumnChart: DataVComponent;
export const ScrollBoard: DataVComponent;
export const ScrollRankingBoard: DataVComponent;

export function useAutoResize(ref?: unknown): {
	width: number;
	height: number;
	domRef: { current: HTMLDivElement | null };
	setWH: () => void;
};

export function co(generator: () => Generator): { end: () => void };
