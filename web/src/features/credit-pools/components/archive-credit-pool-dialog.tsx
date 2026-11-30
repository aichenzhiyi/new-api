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
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { ConfirmDialog } from '@/components/confirm-dialog'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { handleServerError } from '@/lib/handle-server-error'

import { archiveCreditPool, creditPoolsQueryKey } from '../api'
import type { CreditPool } from '../types'

export function ArchiveCreditPoolDialog(props: {
  pool: CreditPool
  onClose: () => void
}) {
  const { t } = useTranslation()
  const client = useQueryClient()
  const [reason, setReason] = useState('')
  const mutation = useMutation({
    mutationFn: () => archiveCreditPool(props.pool.id, reason.trim()),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: creditPoolsQueryKey })
      toast.success(t('Credit pool archived'))
      props.onClose()
    },
    onError: (error) => handleServerError(error),
  })
  return (
    <ConfirmDialog
      open
      onOpenChange={(open) => {
        if (!open && !mutation.isPending) props.onClose()
      }}
      title={t('Archive credit pool')}
      desc={t(
        'Archive “{{name}}”? Its identity and history will be retained. This external balance cannot be registered again.',
        { name: props.pool.name }
      )}
      confirmText={t('Archive')}
      destructive
      disabled={!reason.trim()}
      isLoading={mutation.isPending}
      handleConfirm={() => mutation.mutate()}
    >
      <div className='space-y-2'>
        <Label htmlFor='pool-archive-reason'>{t('Change reason')}</Label>
        <Textarea
          id='pool-archive-reason'
          maxLength={255}
          value={reason}
          disabled={mutation.isPending}
          onChange={(event) => setReason(event.target.value)}
        />
      </div>
    </ConfirmDialog>
  )
}
