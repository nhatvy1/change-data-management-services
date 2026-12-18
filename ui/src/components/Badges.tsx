import type { Channel, ResultType } from '../types/api'

const CHANNEL_LABEL: Record<Channel, string> = {
  polling: 'Polling',
  webhook: 'Webhook',
  excel: 'Excel',
}

type ResultLabelKey = ResultType | 'success' | 'partial'

const RESULT_LABEL: Record<ResultLabelKey, string> = {
  accepted: 'Đã nhận',
  duplicate: 'Trùng lặp',
  stale: 'Bản cũ',
  conflict: 'Xung đột',
  rejected: 'Bị từ chối',
  failed: 'Thất bại',
  success: 'Thành công',
  partial: 'Một phần',
}

const STATUS_LABEL: Record<string, string> = {
  active: 'Đang bán',
  inactive: 'Ngừng bán',
  discontinued: 'Khai tử',
}

export function channelLabel(channel: string): string {
  return CHANNEL_LABEL[channel as Channel] ?? channel
}

export function resultLabel(result: string): string {
  return RESULT_LABEL[result as ResultLabelKey] ?? result
}

export function ChannelBadge({ channel }: { channel: Channel | string }) {
  return <span className={`badge channel-${channel}`}>{channelLabel(channel)}</span>
}

export function ResultBadge({ result }: { result: ResultType | string }) {
  return <span className={`badge result-${result}`}>{resultLabel(result)}</span>
}

export function StatusBadge({ status }: { status: string }) {
  return <span className={`badge status-${status}`}>{STATUS_LABEL[status] ?? status}</span>
}
