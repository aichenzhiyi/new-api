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
import { lazy, Suspense, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Dialog } from '@/components/dialog'
import { LoadingState } from '@/components/loading-state'
import { Button } from '@/components/ui/button'

const CreditPools = lazy(() =>
  import('../index').then((module) => ({ default: module.CreditPools }))
)

export function CreditPoolsButton() {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  return (
    <>
      <Button variant='outline' onClick={() => setOpen(true)}>
        {t('Credit pools')}
      </Button>
      {open && (
        <Dialog
          open
          title={t('Credit pools')}
          onOpenChange={setOpen}
          contentClassName='sm:max-w-6xl'
          contentHeight='75vh'
        >
          <Suspense fallback={<LoadingState />}>
            <CreditPools />
          </Suspense>
        </Dialog>
      )}
    </>
  )
}
