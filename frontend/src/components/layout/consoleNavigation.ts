import type { Component } from 'vue'

export interface ConsoleLink {
  path: string
  label: string
  icon: Component
  keywords?: string
  native?: boolean
}
