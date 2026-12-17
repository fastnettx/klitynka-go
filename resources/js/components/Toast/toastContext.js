import { createContext, useContext } from 'react'

export const ToastContext = createContext(null)

/**
 * Короткі повідомлення внизу екрана: `toast.success('Збережено')`,
 * `toast.error('Не вдалося перемістити. Спробуйте ще раз.')`.
 */
export function useToast() {
  const context = useContext(ToastContext)

  if (!context) {
    throw new Error('useToast() працює лише всередині <ToastProvider>.')
  }

  return context
}
