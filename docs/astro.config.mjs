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
        {
          label: 'Priority',
          items: [
            { label: "Ritesh's Speedrun", slug: 'wishlist/ritesh' },
          ],
        },
        {
          label: 'Wishlist',
          items: [
            { label: "Kiran's Wishes", slug: 'wishlist/kiran' },
            { label: "Menon's Wishes", slug: 'wishlist/menon' },
          ],
        },
      ],
    }),
  ],
});
