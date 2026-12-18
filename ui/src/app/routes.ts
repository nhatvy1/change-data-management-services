import type { LucideIcon } from 'lucide-react'
import { FlaskConical, GitCommitVertical, LayoutDashboard, Package, ScrollText } from 'lucide-react'

export interface AppRoute {
  path: string
  navLabel: string
  title: string
  subtitle: string
  icon: LucideIcon
}

/** Single source of truth for navigation, route meta and the topbar heading. */
export const APP_ROUTES: AppRoute[] = [
  {
    path: '/',
    navLabel: 'Tổng quan',
    title: 'Tổng quan',
    subtitle: 'Bức tranh tổng thể về sản phẩm, thay đổi đã lưu và các lượt ingestion.',
    icon: LayoutDashboard,
  },
  {
    path: '/products',
    navLabel: 'Sản phẩm',
    title: 'Sản phẩm',
    subtitle: 'Trạng thái tồn kho mới nhất — chỉ phiên bản mới hơn được phép ghi đè.',
    icon: Package,
  },
  {
    path: '/changes',
    navLabel: 'Lịch sử thay đổi',
    title: 'Lịch sử thay đổi',
    subtitle: 'Các change key duy nhất đã được chấp nhận vào change database.',
    icon: GitCommitVertical,
  },
  {
    path: '/ingestion',
    navLabel: 'Nhập liệu & Demo',
    title: 'Nhập liệu & Demo',
    subtitle: 'Điều khiển Inventory Emulator, polling, webhook, Excel và kịch bản đồng thời.',
    icon: FlaskConical,
  },
  {
    path: '/events',
    navLabel: 'Nhật ký ingestion',
    title: 'Nhật ký ingestion',
    subtitle: 'Quan sát mọi lượt nhận: accepted, duplicate, stale, conflict, rejected.',
    icon: ScrollText,
  },
]

export const DEFAULT_ROUTE = APP_ROUTES[0]

export function findRoute(pathname: string): AppRoute {
  return APP_ROUTES.find((route) => route.path === pathname) ?? DEFAULT_ROUTE
}
