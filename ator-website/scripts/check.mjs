import fs from 'node:fs';
import path from 'node:path';
import vm from 'node:vm';
import { fileURLToPath } from 'node:url';
import { docs } from '../src/docs.mjs';
const root=path.resolve(path.dirname(fileURLToPath(import.meta.url)),'../dist'),files=[],errors=[];
function walk(dir){for(const entry of fs.readdirSync(dir,{withFileTypes:true})){const p=path.join(dir,entry.name);if(entry.isDirectory())walk(p);else files.push(p);}}walk(root);
const pages=files.filter(f=>f.endsWith('.html')),ids=new Map();
for(const file of pages){const html=fs.readFileSync(file,'utf8');const all=[...html.matchAll(/\bid="([^"]+)"/g)].map(x=>x[1]);ids.set(file,new Set(all));if(new Set(all).size!==all.length)errors.push(`Duplicate IDs: ${path.relative(root,file)}`);if((html.match(/<h1\b/g)||[]).length!==1)errors.push(`Expected one h1: ${file}`);if(!html.includes('<title>')||!html.includes('name="description"'))errors.push(`Missing metadata: ${file}`);if(!html.includes('id="main"'))errors.push(`Missing main landmark: ${file}`);}
let links=0;
for(const file of pages){const html=fs.readFileSync(file,'utf8');for(const match of html.matchAll(/\b(?:href|src)="([^"]+)"/g)){const value=match[1];if(/^(https?:|mailto:|data:)/.test(value))continue;links++;const [pathname,fragment]=value.split('#');const target=pathname?(pathname.startsWith('/')?path.join(root,pathname):path.resolve(path.dirname(file),pathname)):file;let dest=target;if(fs.existsSync(dest)&&fs.statSync(dest).isDirectory())dest=path.join(dest,'index.html');if(!fs.existsSync(dest))errors.push(`Broken link ${value} in ${path.relative(root,file)}`);else if(fragment&&ids.has(dest)&&!ids.get(dest).has(fragment))errors.push(`Missing anchor ${value} in ${path.relative(root,file)}`);}}
new vm.Script(fs.readFileSync(path.join(root,'assets/app.js'),'utf8'));
const index=JSON.parse(fs.readFileSync(path.join(root,'assets/search-index.json'),'utf8'));
if(index.length!==docs.length)errors.push('Search index does not include every guide');
for(const item of index){if(!item.text||!fs.existsSync(path.join(root,item.url,'index.html')))errors.push('Invalid search record: '+item.url);}
for(const name of ['assistant','doc-analyzer']){const zip=fs.readFileSync(path.join(root,`downloads/${name}.zip`));if(zip.readUInt32LE(0)!==0x04034b50||zip.readUInt32LE(zip.length-22)!==0x06054b50)errors.push('Invalid ZIP envelope: '+name);}
if(errors.length){console.error(errors.join('\n'));process.exitCode=1;}else console.log(`PASS: ${pages.length} pages, ${links} internal links/assets/anchors, ${index.length} search records, browser script syntax, and starter ZIP envelopes.`);
