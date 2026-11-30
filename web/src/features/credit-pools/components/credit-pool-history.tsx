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
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Dialog } from '@/components/dialog'
import { EmptyState } from '@/components/empty-state'
import { ErrorState } from '@/components/error-state'
import { LoadingState } from '@/components/loading-state'
import { Button } from '@/components/ui/button'
import { toIntlLocale } from '@/i18n/languages'
import { formatNumber, formatTimestampToDate } from '@/lib/format'
import { useAuthStore } from '@/stores/auth-store'

import { creditPoolsQueryKey, getCreditPoolHistory } from '../api'
import type { CreditPool } from '../types'

export function CreditPoolHistory(props: {
  pool: CreditPool
  onClose: () => void
}) {
  const { t, i18n } = useTranslation()
  const userId = useAuthStore((state) => state.auth.user?.id)
  const locale = toIntlLocale(i18n.resolvedLanguage || i18n.language)
  const [page, setPage] = useState(1)
  const history = useQuery({
    queryKey: [...creditPoolsQueryKey, userId, props.pool.id, 'history', page],
    queryFn: () => getCreditPoolHistory(props.pool.id, page),
  })
  const actions = {
    create: t('Create'),
    update: t('Edit'),
    archive: t('Archive'),
  }
  const kinds = {
    cash: t('Cash balance'),
    gift: t('Gift credit'),
    token: t('Token resource package'),
  }
  return (
    <Dialog
      open
      title={t('Pool configuration history')}
      description={props.pool.name}
      onOpenChange={(open) => {
        if (!open) props.onClose()
      }}
      contentClassName='sm:max-w-3xl'
      footer={
        <>
          <Button
            variant='outline'
            disabled={page === 1 || history.isFetching}
            onClick={() => setPage((current) => current - 1)}
          >
            {t('Previous')}
          </Button>
          <span>{formatNumber(page, locale)}</span>
          <Button
            variant='outline'
            disabled={
              !history.data ||
              page * 10 >= history.data.total ||
              history.isFetching
            }
            onClick={() => setPage((current) => current + 1)}
          >
            {t('Next')}
          </Button>
        </>
      }
    >
      {history.isError && <ErrorState onRetry={() => void history.refetch()} />}
      {history.isPending && <LoadingState />}
      {history.data?.items.length === 0 && (
        <EmptyState title={t('No records')} />
      )}
      <div className='space-y-4'>
        {history.data?.items.map((revision) => (
          <article
            key={revision.id}
            className='space-y-2 rounded-md border p-4 text-sm'
          >
            <h3 className='font-medium'>
              {formatTimestampToDate(revision.effective_at)} ·{' '}
              {actions[revision.action]}
            </h3>
            <p>
              {t('Operator ID')}: {formatNumber(revision.actor_id, locale)}
            </p>
            <p className='break-words'>
              {t('Change reason')}: {revision.reason}
            </p>
            <p className='break-words'>
              {revision.configuration.code} · {revision.configuration.name} ·{' '}
              {revision.configuration.account_name}
            </p>
            <p>
              {kinds[revision.configuration.kind]} ·{' '}
              {revision.configuration.resource_ref || '—'}
            </p>
            {revision.configuration.project_id === 0 && (
              <p className='break-words'>
                {t('Visible projects')}:{' '}
                {revision.configuration.projects
                  .map((project) => `${project.code}（${project.name}）`)
                  .join(', ') || '—'}
              </p>
            )}
            <p>
              {revision.configuration.project_id === 0
                ? t('Shared pool')
                : `${revision.configuration.project_code}（${revision.configuration.project_name}）`}{' '}
              · {revision.configuration.unit} ·{' '}
              {revision.configuration.enabled ? t('Enabled') : t('Disabled')}
            </p>
            <p className='break-words'>
              {t('Linked models')}:{' '}
              {revision.configuration.models
                .map((model) => model.model_name)
                .join(', ') || '—'}
            </p>
            <p className='break-words'>
              {t('Linked channels')}:{' '}
              {revision.configuration.channels
                .map((channel) => channel.channel_name)
                .join(', ') || '—'}
            </p>
            <p className='break-words'>
              {t('Owner')}: {revision.configuration.owner || '—'}
            </p>
            <p className='break-words'>
              {t('Description')}: {revision.configuration.description || '—'}
            </p>
          </article>
        ))}
      </div>
    </Dialog>
  )
}
