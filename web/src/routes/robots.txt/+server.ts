import { buildRobots } from '#lib/site.ts';

export const prerender = true;

export const GET = () => new Response(buildRobots(), { headers: { 'Content-Type': 'text/plain' } });
