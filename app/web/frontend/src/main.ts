import { mount } from 'svelte'
import './app.css'
import './styles/app-main.css'
import App from './App.svelte'

const app = mount(App, {
  target: document.getElementById('app')!,
})

export default app
