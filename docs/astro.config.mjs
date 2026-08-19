// @ts-check
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

// https://astro.build/config
export default defineConfig({
	integrations: [
		starlight({
			title: 'Conference App API',
			sidebar: [
				{
					label: 'API Reference',
					items: [{ label: 'API routes', slug: 'api-reference' }],
				},
			],
		}),
	],
});
