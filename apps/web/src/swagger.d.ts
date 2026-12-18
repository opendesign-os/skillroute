declare module 'swagger-ui-dist/swagger-ui-es-bundle.js' {
  export default function SwaggerUIBundle(options: {
    domNode: HTMLElement
    url: string
    deepLinking?: boolean
    persistAuthorization?: boolean
    displayRequestDuration?: boolean
    filter?: boolean
    docExpansion?: 'list' | 'full' | 'none'
    defaultModelsExpandDepth?: number
  }): void
}
