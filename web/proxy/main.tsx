import { lazy, Suspense } from 'react'
import { createRoot } from 'react-dom/client'
import './styles.css'

const Console = lazy(() => import('./app'))
const root = document.querySelector('#root')
if (!root)
  throw new Error('Missing application root')

createRoot(root).render(
  <Suspense fallback={<p role="status">正在加载管理台…</p>}>
    <Console />
  </Suspense>,
)
