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
import { useQuery } from '@tanstack/react-query'
import type {
  ColumnDef,
  PaginationState,
  ColumnFiltersState,
} from '@tanstack/react-table'
import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTablePage, useDataTable } from '@/components/data-table'
import { ErrorState } from '@/components/error-state'
import { toIntlLocale } from '@/i18n/languages'
import { api } from '@/lib/api'
import { formatNumber, formatTimestampToDate } from '@/lib/format'
import { requireServerSuccess } from '@/lib/server-error-message'
import { useAuthStore } from '@/stores/auth-store'

interface ProjectUsageRow {
  id: number
  created_at: number
  model_name: string
  project_name: string
  department_name: string
  token_name: string
  channel_id: number
  actual_channel_id?: number
  supplier_account_name: string
  prompt_tokens: number
  completion_tokens: number
  is_stream: boolean
  type: number
  usage_source: string
  request_id: string
  upstream_request_id: string
}
const emptyUsage: ProjectUsageRow[] = []

export function ProjectUsage(props: { projectId: number }) {
  const { t, i18n } = useTranslation()
  const locale = toIntlLocale(i18n.resolvedLanguage || i18n.language)
  const actorId = useAuthStore((state) => state.auth.user?.id)
  const [columnFilters, setColumnFilters] = useState<ColumnFiltersState>([])
  const [pagination, setPagination] = useState<PaginationState>({
    pageIndex: 0,
    pageSize: 10,
  })
  const query = useQuery({
    queryKey: ['project-usage', actorId, props.projectId, pagination],
    queryFn: async () => {
      const result = await api.get<{
        success: boolean
        message?: string
        data: { items: ProjectUsageRow[]; total: number }
      }>(`/api/projects/${props.projectId}/usage-logs`, {
        params: { p: pagination.pageIndex + 1, page_size: pagination.pageSize },
      })
      return requireServerSuccess(result.data).data
    },
  })
  const columns = useMemo<ColumnDef<ProjectUsageRow>[]>(
    () => [
      {
        accessorKey: 'created_at',
        header: t('Created At'),
        cell: ({ row }) => formatTimestampToDate(row.original.created_at),
      },
      {
        accessorKey: 'model_name',
        header: t('Model'),
        meta: { mobileTitle: true },
      },
      { accessorKey: 'project_name', header: t('Project name') },
      { accessorKey: 'department_name', header: t('Cost-bearing department') },
      { accessorKey: 'token_name', header: t('API Key') },
      {
        accessorKey: 'channel_id',
        header: t('Channel'),
        cell: ({ row }) =>
          row.original.actual_channel_id || row.original.channel_id,
      },
      {
        accessorKey: 'supplier_account_name',
        header: t('Procurement account name'),
        cell: ({ row }) =>
          row.original.supplier_account_name ||
          t('Unassigned procurement account'),
      },
      {
        accessorKey: 'prompt_tokens',
        header: t('Input Tokens'),
        cell: ({ row }) => formatNumber(row.original.prompt_tokens, locale),
      },
      {
        accessorKey: 'completion_tokens',
        header: t('Output Tokens'),
        cell: ({ row }) => formatNumber(row.original.completion_tokens, locale),
      },
      {
        accessorKey: 'is_stream',
        header: t('Stream'),
        cell: ({ row }) => (row.original.is_stream ? t('Yes') : t('No')),
      },
      {
        accessorKey: 'type',
        header: t('Type'),
        cell: ({ row }) => {
          if (row.original.type === 5) return t('Error')
          if (row.original.type === 6) return t('Refund')
          return t('Consumption')
        },
      },
      {
        accessorKey: 'usage_source',
        header: t('Usage source'),
        cell: ({ row }) => {
          if (row.original.usage_source === 'upstream') {
            return t('Upstream reported')
          }
          if (
            ['local_estimate', 'local', 'estimated', 'fallback'].includes(
              row.original.usage_source
            )
          ) {
            return t('Local estimate')
          }
          if (row.original.usage_source === 'none') return t('No usage')
          if (row.original.usage_source === 'task_adjustment') {
            return t('Task adjustment')
          }
          return t('Unknown')
        },
      },
      { accessorKey: 'request_id', header: t('Request ID') },
      { accessorKey: 'upstream_request_id', header: t('Upstream request ID') },
    ],
    [locale, t]
  )
  const { table } = useDataTable({
    data: query.data?.items ?? emptyUsage,
    columns,
    pagination,
    onPaginationChange: setPagination,
    manualPagination: true,
    pageCount: Math.ceil((query.data?.total ?? 0) / pagination.pageSize),
    getRowId: (row) => String(row.id),
    columnFilters,
    onColumnFiltersChange: setColumnFilters,
  })
  if (query.isError) return <ErrorState onRetry={() => void query.refetch()} />
  return (
    <DataTablePage
      table={table}
      columns={columns}
      isLoading={query.isPending}
      isFetching={query.isFetching}
      emptyTitle={t('No project usage records')}
      emptyDescription={t(
        'Only requests recorded after project credentials were configured appear here.'
      )}
      skeletonKeyPrefix='project-usage'
    />
  )
}
