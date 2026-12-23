// The landing page. The scenes are in landing/, their times in landing/timeline.js.
import { mount } from 'svelte';
import './styles.css';
import { injectSprite } from './sprite.js';
import Landing from './landing/Landing.svelte';

injectSprite();
mount(Landing, { target: document.getElementById('stage') });
