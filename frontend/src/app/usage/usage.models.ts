export type Tool = 'devin' | 'copilot' | 'bedrock';

export interface ToolTotals {
  quantity: number;
  cost_usd: number;
  events: number;
}

export interface Summary {
  developer_id: string;
  month: string;
  total_cost_usd: number;
  total_events: number;
  by_tool: Record<Tool, ToolTotals>;
  last_activity: string | null;
}

export interface UsageEvent {
  event_id: string;
  tool: Tool;
  quantity: number;
  cost_usd: number;
  timestamp: string;
}

export interface EventPage {
  items: UsageEvent[];
  next_token?: string;
}

export const UNITS: Record<Tool, string> = {
  devin: 'ACUs',
  copilot: 'requisições',
  bedrock: 'tokens',
};
