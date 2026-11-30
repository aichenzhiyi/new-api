/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
export interface CreditPool {
  id: number
  code: string
  name: string
  supplier_account_id: number
  account_name: string
  project_id: number
  project_code: string
  project_name: string
  kind: 'cash' | 'gift' | 'token'
  unit: string
  resource_ref: string
  owner: string
  description: string
  enabled: boolean
  created_time: number
  updated_time: number
  archived_time: number
  project_ids: number[]
  projects: { id: number; code: string; name: string; enabled: boolean }[]
  models: { model_id: number; model_name: string }[]
  channels: { channel_id: number; channel_name: string }[]
  can_manage: boolean
}
export interface CreditPoolOptions {
  can_create: boolean
  accounts: { id: number; name: string; currency: string; enabled: boolean }[]
  projects: { id: number; code: string; name: string; enabled: boolean }[]
  models: { id: number; model_name: string }[]
  channels: { id: number; name: string; supplier_account_id: number }[]
}
export interface CreditPoolRevision {
  id: number
  pool_id: number
  actor_id: number
  effective_at: number
  action: 'create' | 'update' | 'archive'
  reason: string
  configuration: CreditPool
}
