import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { docs } from '../src/docs.mjs';
import { pages, docBody, workflowSamples } from '../src/pages.mjs';
import { shell } from '../src/components.mjs';
import { config } from '../src/config.mjs';
const root=path.resolve(path.dirname(fileURLToPath(import.meta.url)),'..');
const dist=path.join(root,'dist');
fs.mkdirSync(dist,{recursive:true});
fs.cpSync(path.join(root,'src/assets'),path.join(dist,'assets'),{recursive:true});
fs.copyFileSync(path.join(root,'src/styles.css'),path.join(dist,'assets/styles.css'));
fs.copyFileSync(path.join(root,'src/app.js'),path.join(dist,'assets/app.js'));
function write(relative,content){const file=path.join(dist,relative);fs.mkdirSync(path.dirname(file),{recursive:true});fs.writeFileSync(file,content);}
const all=[...pages,...docs.map(d=>({title:d.title,description:d.description,path:`/docs/${d.slug}/`,active:'Docs',className:'documentation',body:docBody(d)}))];
for(const page of all){write(page.path==='/404.html'?'404.html':path.join(page.path.slice(1),'index.html'),shell(page));}
const plain=html=>html.replace(/<[^>]+>/g,' ').replaceAll('&lt;','<').replaceAll('&gt;','>').replaceAll('&amp;','&').replaceAll('&quot;','"').replace(/\s+/g,' ').trim();
write('assets/search-index.json',JSON.stringify(docs.map(d=>({title:d.title,description:d.description,group:d.group,url:`/docs/${d.slug}/`,text:d.sections.map(s=>s.title+' '+plain(s.body)).join(' ')}))));
write('assets/workflows.json',JSON.stringify(workflowSamples));
write('robots.txt',`User-agent: *\nAllow: /\nSitemap: ${config.origin}/sitemap.xml\n`);
// Keep GitHub Pages custom-domain metadata in every generated distribution.
write('CNAME','ator.buildnautomate.com\n');
write('.nojekyll','');
write('sitemap.xml',`<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">${all.filter(p=>p.path!=='/404.html').map(p=>`<url><loc>${config.origin}${p.path}</loc></url>`).join('')}</urlset>`);
write('downloads/agent-v1alpha1.schema.json',fs.readFileSync(path.join(root,'src/examples/agent-v1alpha1.schema.json')));
// Standard ZIP archives (stored entries) keep starter downloads dependency-free.
const crcTable=Array.from({length:256},(_,n)=>{for(let k=0;k<8;k++)n=n&1?0xedb88320^(n>>>1):n>>>1;return n>>>0;});
const crc32=buffer=>{let crc=0xffffffff;for(const byte of buffer)crc=crcTable[(crc^byte)&255]^(crc>>>8);return (crc^0xffffffff)>>>0;};
function zipPackage(name){
  const base=path.join(root,'src/examples',name),files=[];
  function walk(dir){for(const entry of fs.readdirSync(dir,{withFileTypes:true}).sort((a,b)=>a.name.localeCompare(b.name))){const target=path.join(dir,entry.name);if(entry.isDirectory())walk(target);else files.push(target);}}walk(base);
  const locals=[],central=[];let offset=0;
  for(const file of files){const filename=Buffer.from(name+'/'+path.relative(base,file).replaceAll(path.sep,'/')),data=fs.readFileSync(file),crc=crc32(data);const h=Buffer.alloc(30);h.writeUInt32LE(0x04034b50);h.writeUInt16LE(20,4);h.writeUInt16LE(0x21,12);h.writeUInt32LE(crc,14);h.writeUInt32LE(data.length,18);h.writeUInt32LE(data.length,22);h.writeUInt16LE(filename.length,26);locals.push(h,filename,data);const c=Buffer.alloc(46);c.writeUInt32LE(0x02014b50);c.writeUInt16LE(20,4);c.writeUInt16LE(20,6);c.writeUInt16LE(0x21,14);c.writeUInt32LE(crc,16);c.writeUInt32LE(data.length,20);c.writeUInt32LE(data.length,24);c.writeUInt16LE(filename.length,28);c.writeUInt32LE(offset,42);central.push(c,filename);offset+=h.length+filename.length+data.length;}
  const directory=Buffer.concat(central),end=Buffer.alloc(22);end.writeUInt32LE(0x06054b50);end.writeUInt16LE(files.length,8);end.writeUInt16LE(files.length,10);end.writeUInt32LE(directory.length,12);end.writeUInt32LE(offset,16);
  write(`downloads/${name}.zip`,Buffer.concat([...locals,directory,end]));
}
zipPackage('assistant');zipPackage('doc-analyzer');
console.log(`Built ${all.length} pages, ${docs.length} searchable guides, 2 starter ZIPs, schema, sitemap, and assets.`);
