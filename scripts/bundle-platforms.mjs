import {cp,mkdir,rm,appendFile} from 'node:fs/promises';
const root=new URL('../',import.meta.url),path=p=>new URL(p,root);
for(const dest of ['apps/desktop/dist/','apps/mobile/www/','apps/browser-extension/dist/']) {await rm(path(dest),{recursive:true,force:true});await mkdir(path(dest),{recursive:true});await cp(path('apps/web/'),path(dest),{recursive:true});}
await cp(path('apps/browser-extension/src/manifest.json'),path('apps/browser-extension/dist/manifest.json'));
await appendFile(path('apps/browser-extension/dist/assets/app.css'),'\nhtml,body{width:380px;min-height:560px;max-height:600px}\n');
console.log('Desktop, mobile, and extension assets generated.');
