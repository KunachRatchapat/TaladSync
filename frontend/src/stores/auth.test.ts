import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { fetchMe, mockLogin } from '@/api/auth'
import { getStoredRole, getStoredToken, setStoredAuth } from '@/api/client'
import { useAuthStore } from '@/stores/auth'
import type { Role, User } from '@/types'

vi.mock('@/api/auth', () => ({
  fetchMe: vi.fn(),
  mockLogin: vi.fn(),
}))

vi.mock('@/api/client', () => ({
  getStoredToken: vi.fn(),
  getStoredRole: vi.fn(),
  setStoredAuth: vi.fn(),
  clearStoredAuth: vi.fn(),
}))

function fakeUser(role: Role): User {
  return {
    id: 1,
    name: 'ผู้ใช้ทดสอบ',
    phone: '0800000000',
    role,
    shopName: '',
    zone: '',
    productType: '',
    lineId: '',
  }
}

function storedSession(token: string | null, role: Role | null) {
  vi.mocked(getStoredToken).mockReturnValue(token)
  vi.mocked(getStoredRole).mockReturnValue(role)
}

describe('ensureRole', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    setActivePinia(createPinia())
  })

  it('ยังไม่มี token → login แล้วเก็บ token คู่กับ role', async () => {
    storedSession(null, null)
    vi.mocked(mockLogin).mockResolvedValue({ token: 'new-token', user: fakeUser('WALKIN') })
    const auth = useAuthStore()

    await auth.ensureRole('WALKIN')

    expect(mockLogin).toHaveBeenCalledWith('WALKIN')
    expect(setStoredAuth).toHaveBeenCalledWith('new-token', 'WALKIN')
    expect(auth.token).toBe('new-token')
  })

  it('มี token ของ role เดียวกัน → ใช้ต่อ ไม่ login ซ้ำ', async () => {
    storedSession('old-token', 'WALKIN')
    vi.mocked(fetchMe).mockResolvedValue(fakeUser('WALKIN'))
    const auth = useAuthStore()

    await auth.ensureRole('WALKIN')

    expect(mockLogin).not.toHaveBeenCalled()
    expect(auth.token).toBe('old-token')
    expect(auth.user).toEqual(fakeUser('WALKIN'))
  })

  it('มี token ของ role อื่น → login ใหม่ด้วย role ที่ขอ', async () => {
    storedSession('walkin-token', 'WALKIN')
    vi.mocked(mockLogin).mockResolvedValue({ token: 'staff-token', user: fakeUser('STAFF') })
    const auth = useAuthStore()

    await auth.ensureRole('STAFF')

    expect(mockLogin).toHaveBeenCalledWith('STAFF')
    expect(auth.token).toBe('staff-token')
    expect(auth.role).toBe('STAFF')
  })
})
