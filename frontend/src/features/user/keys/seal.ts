import type { KeySeal } from '@/api/keys'

// Version 1 stores base64(IV || ciphertext || 128-bit tag), with a separate salt.
const iterations = 310_000
const encode = (bytes: Uint8Array) => btoa(String.fromCharCode(...bytes))
const decode = (value: string) => Uint8Array.from(atob(value), c => c.charCodeAt(0))

async function derive(password: string, salt: Uint8Array) {
  if (!password) throw new Error('Password required')
  const material = await crypto.subtle.importKey('raw', new TextEncoder().encode(password), 'PBKDF2', false, ['deriveKey'])
  return crypto.subtle.deriveKey({ name: 'PBKDF2', salt, iterations, hash: 'SHA-256' }, material,
    { name: 'AES-GCM', length: 256 }, false, ['encrypt', 'decrypt'])
}

export async function sealKey(value: string, password: string): Promise<KeySeal> {
  if (!value) throw new Error('Key required')
  const salt = crypto.getRandomValues(new Uint8Array(16))
  const iv = crypto.getRandomValues(new Uint8Array(12))
  const key = await derive(password, salt)
  const ciphertext = await crypto.subtle.encrypt({ name: 'AES-GCM', iv }, key, new TextEncoder().encode(value))
  const blob = new Uint8Array(iv.length + ciphertext.byteLength)
  blob.set(iv)
  blob.set(new Uint8Array(ciphertext), iv.length)
  return { version: 1, kdf: { algo: 'PBKDF2-SHA256', salt: encode(salt), iterations }, sealed: encode(blob) }
}

export async function openKey(seal: KeySeal, password: string): Promise<string> {
  if (seal.version !== 1 || seal.kdf.algo !== 'PBKDF2-SHA256' || seal.kdf.iterations !== iterations) {
    throw new Error('Unsupported seal')
  }
  const bytes = decode(seal.sealed)
  const salt = decode(seal.kdf.salt)
  if (bytes.length <= 28 || salt.length !== 16) throw new Error('Invalid seal')
  const key = await derive(password, salt)
  const plaintext = await crypto.subtle.decrypt({ name: 'AES-GCM', iv: bytes.slice(0, 12) }, key, bytes.slice(12))
  return new TextDecoder().decode(plaintext)
}
