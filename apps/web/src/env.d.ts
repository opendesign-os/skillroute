interface ImportMetaEnv {
  readonly VITE_OIDC_ISSUER: string
  readonly VITE_OIDC_CLIENT: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
