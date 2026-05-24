export interface ApiResponse<T> {
  code: number
  message: string
  data: T
}

export interface User {
  id: string
  email: string
  name: string
  avatar: string
}

export interface Document {
  id: string
  owner_id: string
  name: string
  icon: string
  created_at: string
  updated_at: string
}

export type ColumnType =
  | 'text'
  | 'number'
  | 'select'
  | 'multiSelect'
  | 'data'
  | 'checkbox'
  | 'user'
  | 'phone'
  | 'email'
  | 'url'
  | 'attachment'
  | 'autoNumber'
  | 'formula'
  | 'lookup'

export interface Column {
  id: string
  name: string
  type: ColumnType
  width: number
  frozen: boolean
  formula?: string
  options?: string[]
  defaultValue?: unknown
}

export interface Table {
  id: string
  doc_id: string
  name: string
  columns: Column[]
  frozen_rows: number
  frozen_cols: number
  created_at: string
  updated_at: string
}

export type CellValue = string | number | boolean | null | string[] | Record<string, unknown>

export interface Row {
  id: string
  table_id: string
  data: Record<string, CellValue>
  created_by: string
  created_at: string
  updated_at: string
}
