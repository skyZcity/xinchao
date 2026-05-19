import api from './index'

export interface MembershipStatus {
  plan: 'free' | 'pro'
  messages_today: number
  messages_limit: number
  can_send_message: boolean
  expired_at: string | null
}

export interface CheckoutResponse {
  checkout_url: string
}

export function getMembership() {
  return api.get<any, { code: number; data: MembershipStatus }>('/membership')
}

export function createCheckout(successUrl: string, cancelUrl: string) {
  return api.post<any, { code: number; data: CheckoutResponse }>('/membership/checkout', {
    success_url: successUrl,
    cancel_url: cancelUrl,
  })
}