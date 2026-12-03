(() => {
  'use strict';
  const $ = (s,r=document) => r.querySelector(s);
  const $$ = (s,r=document) => [...r.querySelectorAll(s)];
  const escape = s => String(s).replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;').replaceAll('"','&quot;');
  let toastTimer;
  function toast(message) { const el=$('#toast'); el.textContent=message; el.classList.add('visible'); clearTimeout(toastTimer); toastTimer=setTimeout(()=>el.classList.remove('visible'),2500); }
  function highlight(root=document) {
    $$('pre code',root).forEach(el => {
      if(el.dataset.highlighted) return;
      el.dataset.highlighted='true';
      const lang=el.className;
      if(!/yaml|bash|json/.test(lang)) return;
      el.innerHTML=el.textContent.split('\n').map(line=>{
        if(/^\s*#/.test(line)) return '<span class="token-comment">'+escape(line)+'</span>';
        if(/yaml/.test(lang)) return escape(line).replace(/^(\s*(?:- )?)([\w.-]+)(:)/, '$1<span class="token-key">$2</span>$3');
        if(/json/.test(lang)) return escape(line).replace(/(&quot;[^&]*?&quot;)(\s*:)/g,'<span class="token-key">$1</span>$2');
        return escape(line).replace(/\b(ator|go|python|npm)\b/g,'<span class="token-key">$1</span>');
      }).join('\n');
    });
  }
  highlight();
  document.addEventListener('click', async event => {
    const button=event.target.closest('.copy-code');
    if(!button) return;
    const text=$('pre code',button.closest('.code-block')).textContent;
    try {
      await navigator.clipboard.writeText(text);
      $('span',button).textContent='Copied'; toast('Command copied to clipboard');
      setTimeout(()=>{const label=$('span',button);if(label)label.textContent='Copy';},1800);
    } catch {
      const selection=window.getSelection(),range=document.createRange();
      range.selectNodeContents($('pre code',button.closest('.code-block')));selection.removeAllRanges();selection.addRange(range);
      toast('Code selected. Press Ctrl+C or ⌘C to copy.');
    }
  });
  $('.theme-toggle')?.addEventListener('click',()=>{
    const theme=document.documentElement.dataset.theme==='dark'?'light':'dark';
    document.documentElement.dataset.theme=theme;
    try{localStorage.setItem('ator-site-theme',theme);}catch{}
    $('.theme-toggle').setAttribute('aria-label',`Switch to ${theme==='dark'?'light':'dark'} theme`);
  });
  const navToggle=$('.menu-toggle'),nav=$('#primary-nav');
  navToggle?.addEventListener('click',()=>{const open=nav.classList.toggle('open');navToggle.setAttribute('aria-expanded',String(open));navToggle.setAttribute('aria-label',open?'Close navigation':'Open navigation');});
  const docsToggle=$('.docs-mobile-toggle'),sidebar=$('#docs-sidebar');
  docsToggle?.addEventListener('click',()=>{const open=sidebar.classList.toggle('open');docsToggle.setAttribute('aria-expanded',String(open));});
  document.addEventListener('click',event=>{
    if(sidebar?.classList.contains('open')&&!sidebar.contains(event.target)&&!docsToggle.contains(event.target)){sidebar.classList.remove('open');docsToggle.setAttribute('aria-expanded','false');}
  });
  document.addEventListener('keydown',event=>{
    if(event.key==='Escape'){
      if(nav?.classList.contains('open')){nav.classList.remove('open');navToggle.setAttribute('aria-expanded','false');navToggle.focus();}
      if(sidebar?.classList.contains('open')){sidebar.classList.remove('open');docsToggle.setAttribute('aria-expanded','false');docsToggle.focus();}
    }
  });
  $$('[role="tablist"]').forEach(list=>list.addEventListener('keydown',event=>{
    const tabs=$$('[role="tab"]',list),index=tabs.indexOf(document.activeElement);
    if(index<0) return;
    let next=index;
    if(event.key==='ArrowRight')next=(index+1)%tabs.length;
    else if(event.key==='ArrowLeft')next=(index-1+tabs.length)%tabs.length;
    else if(event.key==='Home')next=0;
    else if(event.key==='End')next=tabs.length-1;
    else return;
    event.preventDefault();tabs[next].focus();tabs[next].click();
  }));
  function selectTab(button){$$('[role="tab"]',button.closest('[role="tablist"]')).forEach(b=>{b.setAttribute('aria-selected',String(b===button));b.tabIndex=b===button?0:-1;});}
  const snippets={
    source:{context:'From the AToR source checkout · Go 1.26+',command:'go build -o bin/ator ./cmd/ator\n./bin/ator --version',note:'Available today. <a href="/docs/installation/#prerequisites">View prerequisites and full setup</a>.'},
    pip:{context:'Python distribution · Planned release channel',command:'# Command template — not yet available\npython -m pip install <official-package-name>',note:'The official PyPI package name and release are not yet confirmed. Use the source installation today. This command is a placeholder, not an available installer.'},
    npm:{context:'Node.js distribution · Planned release channel',command:'# Command template — not yet available\nnpm install -g <official-package-name>',note:'The official npm package name and release are not yet confirmed. Use the source installation today. This command is a placeholder, not an available installer.'}
  };
  $$('[data-method]').forEach(button=>button.addEventListener('click',()=>{
    selectTab(button);
    const sample=snippets[button.dataset.method],panel=$('#install-panel',button.closest('[data-install]'));
    panel.setAttribute('aria-labelledby',button.id);
    $('.install-context',panel).textContent=sample.context;
    const code=$('pre code',panel);code.textContent=sample.command;delete code.dataset.highlighted;
    $('.install-note',panel).innerHTML=sample.note;
    const copy=$('.copy-code',panel);if(copy){copy.disabled=button.dataset.method!=='source';$('span',copy).textContent=copy.disabled?'Not released':'Copy';}
    highlight(panel);
  }));
  let workflows;
  $$('[data-workflow]').forEach(button=>button.addEventListener('click',async()=>{
    try {
      workflows ||= await fetch('/assets/workflows.json').then(r=>{if(!r.ok)throw new Error();return r.json();});
      selectTab(button);
      const sample=workflows[button.dataset.workflow],panel=$('#workflow-panel');
      panel.setAttribute('aria-labelledby',button.id);
      $('.workflow-copy h3',panel).textContent=sample.title;
      $('.workflow-copy p',panel).textContent=sample.text;
      const link=$('.workflow-copy .text-link',panel);link.textContent=sample.label;link.href=sample.href;
      $('.code-label>span',panel).textContent=sample.file;
      $('.copy-code',panel).setAttribute('aria-label','Copy '+sample.file+' code');
      const code=$('pre code',panel);code.textContent=sample.code;code.className='language-'+sample.language;delete code.dataset.highlighted;
      $('.workflow-code',panel).scrollTop=0;highlight(panel);
    } catch {toast('Could not load the example. Open the documentation to continue.');}
  }));
  const dialog=$('#search-dialog'),input=$('#search-input'),results=$('#search-results');
  let searchIndex=null,activeIndex=-1,lastTrigger=null,searchError=false;
  const normalize=text=>text.toLowerCase().replace(/[^a-z0-9-]+/g,' ').trim();
  function renderSearch(){
    if(!searchIndex){results.innerHTML=`<p class="search-empty">${searchError?'Search could not load. <a href="/docs/">Browse the documentation</a>.':'Loading documentation…'}</p>`;return;}
    const terms=normalize(input.value).split(/\s+/).filter(Boolean);
    let matches=terms.length?searchIndex.map(item=>{
      const title=normalize(item.title),summary=normalize(item.description),body=normalize(item.text);
      const score=terms.reduce((n,t)=>n+(title.includes(t)?8:0)+(summary.includes(t)?3:0)+(body.includes(t)?1:0),0);
      return {...item,score,match:terms.every(t=>title.includes(t)||summary.includes(t)||body.includes(t))};
    }).filter(x=>x.match).sort((a,b)=>b.score-a.score).slice(0,8):searchIndex.filter(x=>['/docs/installation/','/docs/quickstart/','/docs/agentfile/','/docs/cli/','/docs/models/'].includes(x.url));
    results.replaceChildren();activeIndex=-1;
    if(!matches.length){const p=document.createElement('p');p.className='search-empty';p.textContent='No results. Try “install”, “model”, “services”, or a CLI command.';results.append(p);return;}
    matches.forEach(item=>{
      const a=document.createElement('a');a.className='search-result';a.href=item.url;
      const category=document.createElement('span');category.textContent=item.group;
      const title=document.createElement('strong');title.textContent=item.title;
      const desc=document.createElement('p');desc.textContent=item.description;
      a.append(category,title,desc);results.append(a);
    });
  }
  async function openSearch(trigger){
    lastTrigger=trigger||document.activeElement;
    if(!dialog.open)dialog.showModal();input.focus();renderSearch();
    if(!searchIndex){try{const response=await fetch('/assets/search-index.json');if(!response.ok)throw new Error();searchIndex=await response.json();searchError=false;}catch{searchError=true;}renderSearch();}
  }
  $$('.search-trigger').forEach(button=>button.addEventListener('click',()=>openSearch(button)));
  $('.close-search').addEventListener('click',()=>dialog.close());
  dialog.addEventListener('click',event=>{if(event.target===dialog){const b=dialog.getBoundingClientRect();if(event.clientX<b.left||event.clientX>b.right||event.clientY<b.top||event.clientY>b.bottom)dialog.close();}});
  dialog.addEventListener('close',()=>lastTrigger?.focus());
  input.addEventListener('input',renderSearch);
  document.addEventListener('keydown',event=>{if((event.metaKey||event.ctrlKey)&&event.key.toLowerCase()==='k'){event.preventDefault();openSearch();}});
  dialog.addEventListener('keydown',event=>{
    const links=$$('.search-result',results);
    if((event.key==='ArrowDown'||event.key==='ArrowUp')&&links.length){
      event.preventDefault();activeIndex=event.key==='ArrowDown'?(activeIndex+1)%links.length:(activeIndex-1+links.length)%links.length;
      links.forEach((a,i)=>a.classList.toggle('active',i===activeIndex));links[activeIndex].scrollIntoView({block:'nearest'});
    }else if(event.key==='Enter'&&document.activeElement===input&&links.length){event.preventDefault();links[Math.max(0,activeIndex)].click();}
  });
  const tocLinks=$$('.doc-toc nav>a');
  if(tocLinks.length&&'IntersectionObserver' in window){
    const observer=new IntersectionObserver(entries=>{for(const entry of entries){if(entry.isIntersecting){tocLinks.forEach(a=>a.classList.toggle('active',a.hash==='#'+entry.target.id));break;}}},{rootMargin:'-12% 0px -65% 0px'});
    $$('.doc-section').forEach(section=>observer.observe(section));
  }
})();
