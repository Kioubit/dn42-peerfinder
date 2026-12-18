import 'bootstrap/dist/css/bootstrap.min.css';
import './main.css';
import './assets/kioubit-auth-button-window.js';

import type { DefineComponent } from 'vue'

declare module 'vue' {
    export interface GlobalComponents {
        'kioubit-auth-btn-window': DefineComponent<Record<string, any>>
    }
}

import { createApp } from 'vue';
import App from './App.vue';

createApp(App)
    .mount('#app');
