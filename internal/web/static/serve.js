var st=Object.defineProperty;var Me=(i,e)=>()=>(i&&(e=i(i=0)),e);var at=(i,e)=>{for(var t in e)st(i,t,{get:e[t],enumerable:!0})};var Ge,Je=Me(()=>{Ge=(function(){"use strict";let i=()=>{},e={morphStyle:"outerHTML",callbacks:{beforeNodeAdded:i,afterNodeAdded:i,beforeNodeMorphed:i,afterNodeMorphed:i,beforeNodeRemoved:i,afterNodeRemoved:i,beforeAttributeUpdated:i},head:{style:"merge",shouldPreserve:f=>f.getAttribute("im-preserve")==="true",shouldReAppend:f=>f.getAttribute("im-re-append")==="true",shouldRemove:i,afterHeadMorphed:i},restoreFocus:!0};function t(f,A,$={}){f=x(f);let E=y(A),w=_(f,E,$),g=n(w,()=>m(w,f,E,d=>d.morphStyle==="innerHTML"?(o(d,f,E),Array.from(f.childNodes)):r(d,f,E)));return w.pantry.remove(),g}function r(f,A,$){let E=y(A);return o(f,E,$,A,A.nextSibling),Array.from(E.childNodes)}function n(f,A){if(!f.config.restoreFocus)return A();let $=document.activeElement;if(!($ instanceof HTMLInputElement||$ instanceof HTMLTextAreaElement))return A();let{id:E,selectionStart:w,selectionEnd:g}=$,d=A();return E&&E!==document.activeElement?.getAttribute("id")&&($=f.target.querySelector(`[id="${E}"]`),$?.focus()),$&&!$.selectionEnd&&g&&$.setSelectionRange(w,g),d}let o=(function(){function f(s,a,c,u=null,v=null){a instanceof HTMLTemplateElement&&c instanceof HTMLTemplateElement&&(a=a.content,c=c.content),u||=a.firstChild;for(let b of c.childNodes){if(u&&u!=v){let C=$(s,b,u,v);if(C){C!==u&&w(s,u,C),l(C,b,s),u=C.nextSibling;continue}}if(b instanceof Element){let C=b.getAttribute("id");if(s.persistentIds.has(C)){let q=g(a,C,u,s);l(q,b,s),u=q.nextSibling;continue}}let S=A(a,b,u,s);S&&(u=S.nextSibling)}for(;u&&u!=v;){let b=u;u=u.nextSibling,E(s,b)}}function A(s,a,c,u){if(u.callbacks.beforeNodeAdded(a)===!1)return null;if(u.idMap.has(a)){let v=document.createElement(a.tagName);return s.insertBefore(v,c),l(v,a,u),u.callbacks.afterNodeAdded(v),v}else{let v=document.importNode(a,!0);return s.insertBefore(v,c),u.callbacks.afterNodeAdded(v),v}}let $=(function(){function s(u,v,b,S){let C=null,q=v.nextSibling,Pe=0,k=b;for(;k&&k!=S;){if(c(k,v)){if(a(u,k,v))return k;C===null&&(u.idMap.has(k)||(C=k))}if(C===null&&q&&c(k,q)&&(Pe++,q=q.nextSibling,Pe>=2&&(C=void 0)),u.activeElementAndParents.includes(k))break;k=k.nextSibling}return C||null}function a(u,v,b){let S=u.idMap.get(v),C=u.idMap.get(b);if(!C||!S)return!1;for(let q of S)if(C.has(q))return!0;return!1}function c(u,v){let b=u,S=v;return b.nodeType===S.nodeType&&b.tagName===S.tagName&&(!b.getAttribute?.("id")||b.getAttribute?.("id")===S.getAttribute?.("id"))}return s})();function E(s,a){if(s.idMap.has(a))h(s.pantry,a,null);else{if(s.callbacks.beforeNodeRemoved(a)===!1)return;a.parentNode?.removeChild(a),s.callbacks.afterNodeRemoved(a)}}function w(s,a,c){let u=a;for(;u&&u!==c;){let v=u;u=u.nextSibling,E(s,v)}return u}function g(s,a,c,u){let v=u.target.getAttribute?.("id")===a&&u.target||u.target.querySelector(`[id="${a}"]`)||u.pantry.querySelector(`[id="${a}"]`);return d(v,u),h(s,v,c),v}function d(s,a){let c=s.getAttribute("id");for(;s=s.parentNode;){let u=a.idMap.get(s);u&&(u.delete(c),u.size||a.idMap.delete(s))}}function h(s,a,c){if(s.moveBefore)try{s.moveBefore(a,c)}catch{s.insertBefore(a,c)}else s.insertBefore(a,c)}return f})(),l=(function(){function f(d,h,s){return s.ignoreActive&&d===document.activeElement?null:(s.callbacks.beforeNodeMorphed(d,h)===!1||(d instanceof HTMLHeadElement&&s.head.ignore||(d instanceof HTMLHeadElement&&s.head.style!=="morph"?p(d,h,s):(A(d,h,s),g(d,s)||o(s,d,h))),s.callbacks.afterNodeMorphed(d,h)),d)}function A(d,h,s){let a=h.nodeType;if(a===1){let c=d,u=h,v=c.attributes,b=u.attributes;for(let S of b)w(S.name,c,"update",s)||c.getAttribute(S.name)!==S.value&&c.setAttribute(S.name,S.value);for(let S=v.length-1;0<=S;S--){let C=v[S];if(C&&!u.hasAttribute(C.name)){if(w(C.name,c,"remove",s))continue;c.removeAttribute(C.name)}}g(c,s)||$(c,u,s)}(a===8||a===3)&&d.nodeValue!==h.nodeValue&&(d.nodeValue=h.nodeValue)}function $(d,h,s){if(d instanceof HTMLInputElement&&h instanceof HTMLInputElement&&h.type!=="file"){let a=h.value,c=d.value;E(d,h,"checked",s),E(d,h,"disabled",s),h.hasAttribute("value")?c!==a&&(w("value",d,"update",s)||(d.setAttribute("value",a),d.value=a)):w("value",d,"remove",s)||(d.value="",d.removeAttribute("value"))}else if(d instanceof HTMLOptionElement&&h instanceof HTMLOptionElement)E(d,h,"selected",s);else if(d instanceof HTMLTextAreaElement&&h instanceof HTMLTextAreaElement){let a=h.value,c=d.value;if(w("value",d,"update",s))return;a!==c&&(d.value=a),d.firstChild&&d.firstChild.nodeValue!==a&&(d.firstChild.nodeValue=a)}}function E(d,h,s,a){let c=h[s],u=d[s];if(c!==u){let v=w(s,d,"update",a);v||(d[s]=h[s]),c?v||d.setAttribute(s,""):w(s,d,"remove",a)||d.removeAttribute(s)}}function w(d,h,s,a){return d==="value"&&a.ignoreActiveValue&&h===document.activeElement?!0:a.callbacks.beforeAttributeUpdated(d,h,s)===!1}function g(d,h){return!!h.ignoreActiveValue&&d===document.activeElement&&d!==document.body}return f})();function m(f,A,$,E){if(f.head.block){let w=A.querySelector("head"),g=$.querySelector("head");if(w&&g){let d=p(w,g,f);return Promise.all(d).then(()=>{let h=Object.assign(f,{head:{block:!1,ignore:!0}});return E(h)})}}return E(f)}function p(f,A,$){let E=[],w=[],g=[],d=[],h=new Map;for(let a of A.children)h.set(a.outerHTML,a);for(let a of f.children){let c=h.has(a.outerHTML),u=$.head.shouldReAppend(a),v=$.head.shouldPreserve(a);c||v?u?w.push(a):(h.delete(a.outerHTML),g.push(a)):$.head.style==="append"?u&&(w.push(a),d.push(a)):$.head.shouldRemove(a)!==!1&&w.push(a)}d.push(...h.values());let s=[];for(let a of d){let c=document.createRange().createContextualFragment(a.outerHTML).firstChild;if($.callbacks.beforeNodeAdded(c)!==!1){if("href"in c&&c.href||"src"in c&&c.src){let u,v=new Promise(function(b){u=b});c.addEventListener("load",function(){u()}),s.push(v)}f.appendChild(c),$.callbacks.afterNodeAdded(c),E.push(c)}}for(let a of w)$.callbacks.beforeNodeRemoved(a)!==!1&&(f.removeChild(a),$.callbacks.afterNodeRemoved(a));return $.head.afterHeadMorphed(f,{added:E,kept:g,removed:w}),s}let _=(function(){function f(s,a,c){let{persistentIds:u,idMap:v}=d(s,a),b=A(c),S=b.morphStyle||"outerHTML";if(!["innerHTML","outerHTML"].includes(S))throw`Do not understand how to morph style ${S}`;return{target:s,newContent:a,config:b,morphStyle:S,ignoreActive:b.ignoreActive,ignoreActiveValue:b.ignoreActiveValue,restoreFocus:b.restoreFocus,idMap:v,persistentIds:u,pantry:$(),activeElementAndParents:E(s),callbacks:b.callbacks,head:b.head}}function A(s){let a=Object.assign({},e);return Object.assign(a,s),a.callbacks=Object.assign({},e.callbacks,s.callbacks),a.head=Object.assign({},e.head,s.head),a}function $(){let s=document.createElement("div");return s.hidden=!0,document.body.insertAdjacentElement("afterend",s),s}function E(s){let a=[],c=document.activeElement;if(c?.tagName!=="BODY"&&s.contains(c))for(;c&&(a.push(c),c!==s);)c=c.parentElement;return a}function w(s){let a=Array.from(s.querySelectorAll("[id]"));return s.getAttribute?.("id")&&a.push(s),a}function g(s,a,c,u){for(let v of u){let b=v.getAttribute("id");if(a.has(b)){let S=v;for(;S;){let C=s.get(S);if(C==null&&(C=new Set,s.set(S,C)),C.add(b),S===c)break;S=S.parentElement}}}}function d(s,a){let c=w(s),u=w(a),v=h(c,u),b=new Map;g(b,v,s,c);let S=a.__idiomorphRoot||a;return g(b,v,S,u),{persistentIds:v,idMap:b}}function h(s,a){let c=new Set,u=new Map;for(let{id:b,tagName:S}of s)u.has(b)?c.add(b):u.set(b,S);let v=new Set;for(let{id:b,tagName:S}of a)v.has(b)?c.add(b):u.get(b)===S&&v.add(b);for(let b of c)v.delete(b);return v}return f})(),{normalizeElement:x,normalizeParent:y}=(function(){let f=new WeakSet;function A(g){return g instanceof Document?g.documentElement:g}function $(g){if(g==null)return document.createElement("div");if(typeof g=="string")return $(w(g));if(f.has(g))return g;if(g instanceof Node){if(g.parentNode)return new E(g);{let d=document.createElement("div");return d.append(g),d}}else{let d=document.createElement("div");for(let h of[...g])d.append(h);return d}}class E{constructor(d){this.originalNode=d,this.realParentNode=d.parentNode,this.previousSibling=d.previousSibling,this.nextSibling=d.nextSibling}get childNodes(){let d=[],h=this.previousSibling?this.previousSibling.nextSibling:this.realParentNode.firstChild;for(;h&&h!=this.nextSibling;)d.push(h),h=h.nextSibling;return d}querySelectorAll(d){return this.childNodes.reduce((h,s)=>{if(s instanceof Element){s.matches(d)&&h.push(s);let a=s.querySelectorAll(d);for(let c=0;c<a.length;c++)h.push(a[c])}return h},[])}insertBefore(d,h){return this.realParentNode.insertBefore(d,h)}moveBefore(d,h){return this.realParentNode.moveBefore(d,h)}get __idiomorphRoot(){return this.originalNode}}function w(g){let d=new DOMParser,h=g.replace(/<svg(\s[^>]*>|>)([\s\S]*?)<\/svg>/gim,"");if(h.match(/<\/html>/)||h.match(/<\/head>/)||h.match(/<\/body>/)){let s=d.parseFromString(g,"text/html");if(h.match(/<\/html>/))return f.add(s),s;{let a=s.firstChild;return a&&f.add(a),a}}else{let a=d.parseFromString("<body><template>"+g+"</template></body>","text/html").body.querySelector("template").content;return f.add(a),a}}return{normalizeElement:A,normalizeParent:$}})();return{morph:t,defaults:e}})()});var Ze={};at(Ze,{appBase:()=>Qe,decodeBase64:()=>le,escapeHtml:()=>gt,normalizePath:()=>Xe,swapContext:()=>Se,viewPath:()=>$t,waitForEngine:()=>yt});function le(i){if(!i)return"";try{return new TextDecoder("utf-8").decode(Uint8Array.from(atob(i),function(e){return e.charCodeAt(0)}))}catch(e){return console.error("bino: decode failed",e),""}}function gt(i){var e=document.createElement("div");return e.textContent=i,e.innerHTML}function Xe(i){return i?i.charAt(0)==="/"?i:"/"+i:"/"}function Qe(){var i=document.querySelector("base");if(!i||!i.href)return"";var e=new URL(i.href,window.location.href).pathname;return e==="/"?"":e.replace(/\/+$/,"")}function $t(){var i=Qe(),e=window.location.pathname||"/";return i&&(e===i||e.indexOf(i+"/")===0)&&(e=e.slice(i.length)),Xe(e)}function yt(){return customElements.get("bn-context")?Promise.resolve():customElements.whenDefined("bn-context")}function Se(i,e){if(!i)return console.debug("bino: swapContext skipped - empty html"),!1;e||(e=new DOMParser);var t=e.parseFromString(i,"text/html"),r=t.querySelector("bn-context"),n=document.querySelector("bn-context");return r?n?(_t(n,r),Ge.morph(n,r.innerHTML,{morphStyle:"innerHTML",callbacks:{beforeAttributeUpdated:function(o,l,m){if(o==="class"&&l.tagName&&l.tagName.includes("-"))return!1}}}),!0):(console.debug("bino: swapContext skipped - live DOM has no <bn-context>"),!1):(console.debug("bino: swapContext skipped - incoming HTML has no <bn-context>"),!1)}function _t(i,e){for(var t=0;t<e.attributes.length;t++){var r=e.attributes[t];r.name!=="class"&&i.getAttribute(r.name)!==r.value&&i.setAttribute(r.name,r.value)}for(var n=i.attributes.length-1;n>=0;n--){var o=i.attributes[n].name;o!=="class"&&(e.hasAttribute(o)||i.removeAttribute(o))}}var we=Me(()=>{Je()});var Z=globalThis,ee=Z.ShadowRoot&&(Z.ShadyCSS===void 0||Z.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,pe=Symbol(),Te=new WeakMap,V=class{constructor(e,t,r){if(this._$cssResult$=!0,r!==pe)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(ee&&e===void 0){let r=t!==void 0&&t.length===1;r&&(e=Te.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),r&&Te.set(t,e))}return e}toString(){return this.cssText}},ke=i=>new V(typeof i=="string"?i:i+"",void 0,pe),W=(i,...e)=>{let t=i.length===1?i[0]:e.reduce((r,n,o)=>r+(l=>{if(l._$cssResult$===!0)return l.cssText;if(typeof l=="number")return l;throw Error("Value passed to 'css' function must be a 'css' function result: "+l+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(n)+i[o+1],i[0]);return new V(t,i,pe)},Re=(i,e)=>{if(ee)i.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let r=document.createElement("style"),n=Z.litNonce;n!==void 0&&r.setAttribute("nonce",n),r.textContent=t.cssText,i.appendChild(r)}},fe=ee?i=>i:i=>i instanceof CSSStyleSheet?(e=>{let t="";for(let r of e.cssRules)t+=r.cssText;return ke(t)})(i):i;var{is:ot,defineProperty:lt,getOwnPropertyDescriptor:dt,getOwnPropertyNames:ct,getOwnPropertySymbols:ut,getPrototypeOf:ht}=Object,te=globalThis,qe=te.trustedTypes,pt=qe?qe.emptyScript:"",ft=te.reactiveElementPolyfillSupport,K=(i,e)=>i,me={toAttribute(i,e){switch(e){case Boolean:i=i?pt:null;break;case Object:case Array:i=i==null?i:JSON.stringify(i)}return i},fromAttribute(i,e){let t=i;switch(e){case Boolean:t=i!==null;break;case Number:t=i===null?null:Number(i);break;case Object:case Array:try{t=JSON.parse(i)}catch{t=null}}return t}},Oe=(i,e)=>!ot(i,e),Le={attribute:!0,type:String,converter:me,reflect:!1,useDefault:!1,hasChanged:Oe};Symbol.metadata??=Symbol("metadata"),te.litPropertyMetadata??=new WeakMap;var L=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=Le){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let r=Symbol(),n=this.getPropertyDescriptor(e,r,t);n!==void 0&&lt(this.prototype,e,n)}}static getPropertyDescriptor(e,t,r){let{get:n,set:o}=dt(this.prototype,e)??{get(){return this[t]},set(l){this[t]=l}};return{get:n,set(l){let m=n?.call(this);o?.call(this,l),this.requestUpdate(e,m,r)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??Le}static _$Ei(){if(this.hasOwnProperty(K("elementProperties")))return;let e=ht(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(K("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(K("properties"))){let t=this.properties,r=[...ct(t),...ut(t)];for(let n of r)this.createProperty(n,t[n])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[r,n]of t)this.elementProperties.set(r,n)}this._$Eh=new Map;for(let[t,r]of this.elementProperties){let n=this._$Eu(t,r);n!==void 0&&this._$Eh.set(n,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let r=new Set(e.flat(1/0).reverse());for(let n of r)t.unshift(fe(n))}else e!==void 0&&t.push(fe(e));return t}static _$Eu(e,t){let r=t.attribute;return r===!1?void 0:typeof r=="string"?r:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let r of t.keys())this.hasOwnProperty(r)&&(e.set(r,this[r]),delete this[r]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return Re(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,r){this._$AK(e,r)}_$ET(e,t){let r=this.constructor.elementProperties.get(e),n=this.constructor._$Eu(e,r);if(n!==void 0&&r.reflect===!0){let o=(r.converter?.toAttribute!==void 0?r.converter:me).toAttribute(t,r.type);this._$Em=e,o==null?this.removeAttribute(n):this.setAttribute(n,o),this._$Em=null}}_$AK(e,t){let r=this.constructor,n=r._$Eh.get(e);if(n!==void 0&&this._$Em!==n){let o=r.getPropertyOptions(n),l=typeof o.converter=="function"?{fromAttribute:o.converter}:o.converter?.fromAttribute!==void 0?o.converter:me;this._$Em=n;let m=l.fromAttribute(t,o.type);this[n]=m??this._$Ej?.get(n)??m,this._$Em=null}}requestUpdate(e,t,r,n=!1,o){if(e!==void 0){let l=this.constructor;if(n===!1&&(o=this[e]),r??=l.getPropertyOptions(e),!((r.hasChanged??Oe)(o,t)||r.useDefault&&r.reflect&&o===this._$Ej?.get(e)&&!this.hasAttribute(l._$Eu(e,r))))return;this.C(e,t,r)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:r,reflect:n,wrapped:o},l){r&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,l??t??this[e]),o!==!0||l!==void 0)||(this._$AL.has(e)||(this.hasUpdated||r||(t=void 0),this._$AL.set(e,t)),n===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[n,o]of this._$Ep)this[n]=o;this._$Ep=void 0}let r=this.constructor.elementProperties;if(r.size>0)for(let[n,o]of r){let{wrapped:l}=o,m=this[n];l!==!0||this._$AL.has(n)||m===void 0||this.C(n,void 0,o,m)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(r=>r.hostUpdate?.()),this.update(t)):this._$EM()}catch(r){throw e=!1,this._$EM(),r}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};L.elementStyles=[],L.shadowRootOptions={mode:"open"},L[K("elementProperties")]=new Map,L[K("finalized")]=new Map,ft?.({ReactiveElement:L}),(te.reactiveElementVersions??=[]).push("2.1.2");var be=globalThis,He=i=>i,re=be.trustedTypes,Ie=re?re.createPolicy("lit-html",{createHTML:i=>i}):void 0,ge="$lit$",O=`lit$${Math.random().toFixed(9).slice(2)}$`,$e="?"+O,mt=`<${$e}>`,N=document,G=()=>N.createComment(""),J=i=>i===null||typeof i!="object"&&typeof i!="function",ye=Array.isArray,je=i=>ye(i)||typeof i?.[Symbol.iterator]=="function",ve=`[ 	
\f\r]`,Y=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,Ne=/-->/g,Be=/>/g,H=RegExp(`>|${ve}(?:([^\\s"'>=/]+)(${ve}*=${ve}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),Ue=/'/g,ze=/"/g,Fe=/^(?:script|style|textarea|title)$/i,_e=i=>(e,...t)=>({_$litType$:i,strings:e,values:t}),M=_e(1),Mt=_e(2),Tt=_e(3),T=Symbol.for("lit-noChange"),P=Symbol.for("lit-nothing"),De=new WeakMap,I=N.createTreeWalker(N,129);function Ve(i,e){if(!ye(i)||!i.hasOwnProperty("raw"))throw Error("invalid template strings array");return Ie!==void 0?Ie.createHTML(e):e}var We=(i,e)=>{let t=i.length-1,r=[],n,o=e===2?"<svg>":e===3?"<math>":"",l=Y;for(let m=0;m<t;m++){let p=i[m],_,x,y=-1,f=0;for(;f<p.length&&(l.lastIndex=f,x=l.exec(p),x!==null);)f=l.lastIndex,l===Y?x[1]==="!--"?l=Ne:x[1]!==void 0?l=Be:x[2]!==void 0?(Fe.test(x[2])&&(n=RegExp("</"+x[2],"g")),l=H):x[3]!==void 0&&(l=H):l===H?x[0]===">"?(l=n??Y,y=-1):x[1]===void 0?y=-2:(y=l.lastIndex-x[2].length,_=x[1],l=x[3]===void 0?H:x[3]==='"'?ze:Ue):l===ze||l===Ue?l=H:l===Ne||l===Be?l=Y:(l=H,n=void 0);let A=l===H&&i[m+1].startsWith("/>")?" ":"";o+=l===Y?p+mt:y>=0?(r.push(_),p.slice(0,y)+ge+p.slice(y)+O+A):p+O+(y===-2?m:A)}return[Ve(i,o+(i[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),r]},X=class i{constructor({strings:e,_$litType$:t},r){let n;this.parts=[];let o=0,l=0,m=e.length-1,p=this.parts,[_,x]=We(e,t);if(this.el=i.createElement(_,r),I.currentNode=this.el.content,t===2||t===3){let y=this.el.content.firstChild;y.replaceWith(...y.childNodes)}for(;(n=I.nextNode())!==null&&p.length<m;){if(n.nodeType===1){if(n.hasAttributes())for(let y of n.getAttributeNames())if(y.endsWith(ge)){let f=x[l++],A=n.getAttribute(y).split(O),$=/([.?@])?(.*)/.exec(f);p.push({type:1,index:o,name:$[2],strings:A,ctor:$[1]==="."?ne:$[1]==="?"?se:$[1]==="@"?ae:U}),n.removeAttribute(y)}else y.startsWith(O)&&(p.push({type:6,index:o}),n.removeAttribute(y));if(Fe.test(n.tagName)){let y=n.textContent.split(O),f=y.length-1;if(f>0){n.textContent=re?re.emptyScript:"";for(let A=0;A<f;A++)n.append(y[A],G()),I.nextNode(),p.push({type:2,index:++o});n.append(y[f],G())}}}else if(n.nodeType===8)if(n.data===$e)p.push({type:2,index:o});else{let y=-1;for(;(y=n.data.indexOf(O,y+1))!==-1;)p.push({type:7,index:o}),y+=O.length-1}o++}}static createElement(e,t){let r=N.createElement("template");return r.innerHTML=e,r}};function B(i,e,t=i,r){if(e===T)return e;let n=r!==void 0?t._$Co?.[r]:t._$Cl,o=J(e)?void 0:e._$litDirective$;return n?.constructor!==o&&(n?._$AO?.(!1),o===void 0?n=void 0:(n=new o(i),n._$AT(i,t,r)),r!==void 0?(t._$Co??=[])[r]=n:t._$Cl=n),n!==void 0&&(e=B(i,n._$AS(i,e.values),n,r)),e}var ie=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:r}=this._$AD,n=(e?.creationScope??N).importNode(t,!0);I.currentNode=n;let o=I.nextNode(),l=0,m=0,p=r[0];for(;p!==void 0;){if(l===p.index){let _;p.type===2?_=new D(o,o.nextSibling,this,e):p.type===1?_=new p.ctor(o,p.name,p.strings,this,e):p.type===6&&(_=new oe(o,this,e)),this._$AV.push(_),p=r[++m]}l!==p?.index&&(o=I.nextNode(),l++)}return I.currentNode=N,n}p(e){let t=0;for(let r of this._$AV)r!==void 0&&(r.strings!==void 0?(r._$AI(e,r,t),t+=r.strings.length-2):r._$AI(e[t])),t++}},D=class i{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,r,n){this.type=2,this._$AH=P,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=r,this.options=n,this._$Cv=n?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=B(this,e,t),J(e)?e===P||e==null||e===""?(this._$AH!==P&&this._$AR(),this._$AH=P):e!==this._$AH&&e!==T&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):je(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==P&&J(this._$AH)?this._$AA.nextSibling.data=e:this.T(N.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:r}=e,n=typeof r=="number"?this._$AC(e):(r.el===void 0&&(r.el=X.createElement(Ve(r.h,r.h[0]),this.options)),r);if(this._$AH?._$AD===n)this._$AH.p(t);else{let o=new ie(n,this),l=o.u(this.options);o.p(t),this.T(l),this._$AH=o}}_$AC(e){let t=De.get(e.strings);return t===void 0&&De.set(e.strings,t=new X(e)),t}k(e){ye(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,r,n=0;for(let o of e)n===t.length?t.push(r=new i(this.O(G()),this.O(G()),this,this.options)):r=t[n],r._$AI(o),n++;n<t.length&&(this._$AR(r&&r._$AB.nextSibling,n),t.length=n)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let r=He(e).nextSibling;He(e).remove(),e=r}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},U=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,r,n,o){this.type=1,this._$AH=P,this._$AN=void 0,this.element=e,this.name=t,this._$AM=n,this.options=o,r.length>2||r[0]!==""||r[1]!==""?(this._$AH=Array(r.length-1).fill(new String),this.strings=r):this._$AH=P}_$AI(e,t=this,r,n){let o=this.strings,l=!1;if(o===void 0)e=B(this,e,t,0),l=!J(e)||e!==this._$AH&&e!==T,l&&(this._$AH=e);else{let m=e,p,_;for(e=o[0],p=0;p<o.length-1;p++)_=B(this,m[r+p],t,p),_===T&&(_=this._$AH[p]),l||=!J(_)||_!==this._$AH[p],_===P?e=P:e!==P&&(e+=(_??"")+o[p+1]),this._$AH[p]=_}l&&!n&&this.j(e)}j(e){e===P?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},ne=class extends U{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===P?void 0:e}},se=class extends U{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==P)}},ae=class extends U{constructor(e,t,r,n,o){super(e,t,r,n,o),this.type=5}_$AI(e,t=this){if((e=B(this,e,t,0)??P)===T)return;let r=this._$AH,n=e===P&&r!==P||e.capture!==r.capture||e.once!==r.once||e.passive!==r.passive,o=e!==P&&(r===P||n);n&&this.element.removeEventListener(this.name,this,r),o&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},oe=class{constructor(e,t,r){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=r}get _$AU(){return this._$AM._$AU}_$AI(e){B(this,e)}},Ke={M:ge,P:O,A:$e,C:1,L:We,R:ie,D:je,V:B,I:D,H:U,N:se,U:ae,B:ne,F:oe},vt=be.litHtmlPolyfillSupport;vt?.(X,D),(be.litHtmlVersions??=[]).push("3.3.2");var Ye=(i,e,t)=>{let r=t?.renderBefore??e,n=r._$litPart$;if(n===void 0){let o=t?.renderBefore??null;r._$litPart$=n=new D(e.insertBefore(G(),o),o,void 0,t??{})}return n._$AI(i),n};var Ae=globalThis,R=class extends L{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=Ye(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return T}};R._$litElement$=!0,R.finalized=!0,Ae.litElementHydrateSupport?.({LitElement:R});var bt=Ae.litElementPolyfillSupport;bt?.({LitElement:R});(Ae.litElementVersions??=[]).push("4.2.2");we();function et(i){var e=!1;function t(){e||(e=!0,setTimeout(function(){e=!1,r()},0))}function r(){var m=document.querySelector("bn-context");if(m){var p=getComputedStyle(m),_=m.clientWidth-parseFloat(p.paddingLeft)-parseFloat(p.paddingRight);_<=0||m.querySelectorAll(":scope > bn-layout-page").forEach(function(x){var y=x.offsetWidth,f=x.offsetHeight;if(!(y<=0)){var A=Math.min(1,_/y);x.style.setProperty("--bino-fit-scale",String(A)),x.style.setProperty("--bino-fit-w",y+"px"),x.style.setProperty("--bino-fit-h",f+"px")}})}}var n=new ResizeObserver(t);n.observe(i);var o=new ResizeObserver(t);function l(){o.disconnect(),document.querySelectorAll("bn-context > bn-layout-page").forEach(function(m){o.observe(m)}),t()}return{rebind:l,schedule:t}}var z={ATTRIBUTE:1,CHILD:2,PROPERTY:3,BOOLEAN_ATTRIBUTE:4,EVENT:5,ELEMENT:6},tt=i=>(...e)=>({_$litDirective$:i,values:e}),de=class{constructor(e){}get _$AU(){return this._$AM._$AU}_$AT(e,t,r){this._$Ct=e,this._$AM=t,this._$Ci=r}_$AS(e,t){return this.update(e,t)}update(e,t){return this.render(...t)}};var{I:Yt}=Ke;var rt=i=>i.strings===void 0;var At={},it=(i,e=At)=>i._$AH=e;var ce=tt(class extends de{constructor(i){if(super(i),i.type!==z.PROPERTY&&i.type!==z.ATTRIBUTE&&i.type!==z.BOOLEAN_ATTRIBUTE)throw Error("The `live` directive is not allowed on child or event bindings");if(!rt(i))throw Error("`live` bindings can only contain a single expression")}render(i){return i}update(i,[e]){if(e===T||e===P)return e;let t=i.element,r=i.name;if(i.type===z.PROPERTY){if(e===t[r])return T}else if(i.type===z.BOOLEAN_ATTRIBUTE){if(!!e===t.hasAttribute(r))return T}else if(i.type===z.ATTRIBUTE&&t.getAttribute(r)===e+"")return T;return it(i),e}});var St="Enter a valid value.",xe=class extends R{static properties={routes:{type:Object},queryParams:{type:Array},missingParams:{type:Array},currentPath:{type:String,attribute:"current-path"},mode:{type:String,reflect:!0},open:{type:Boolean,reflect:!0},_loading:{state:!0}};static styles=W`
    :host {
      width: var(--bino-sidebar-width);
      min-width: var(--bino-sidebar-width);
      background: var(--bino-surface);
      border-right: 1px solid var(--bino-border);
      padding: var(--bino-space-md);
      /* clear the shell's floating sidebar toggle */
      padding-top: calc(44px + var(--bino-space-md) + env(safe-area-inset-top, 0px));
      padding-left: calc(var(--bino-space-md) + env(safe-area-inset-left, 0px));
      padding-bottom: calc(var(--bino-space-md) + env(safe-area-inset-bottom, 0px));
      display: flex;
      flex-direction: column;
      gap: var(--bino-space-md);
      overflow-y: auto;
      overscroll-behavior: contain;
      height: 100%;
      font-family: var(--bino-font-sans);
      transition: width var(--bino-transition-normal),
        min-width var(--bino-transition-normal),
        transform var(--bino-transition-normal);
    }
    :host([mode="pinned"]:not([open])) {
      width: 0;
      min-width: 0;
      padding-left: 0;
      padding-right: 0;
      border-right: none;
      overflow: hidden;
    }
    :host([mode="drawer"]) {
      position: fixed;
      top: 0;
      bottom: 0;
      left: 0;
      box-sizing: border-box;
      width: min(320px, 85vw);
      min-width: 0;
      height: auto;
      z-index: var(--bino-z-dropdown);
      transform: translateX(-100%);
    }
    :host([mode="drawer"][open]) {
      transform: translateX(0);
      box-shadow: var(--bino-shadow-page);
    }
    :host([hidden]) {
      display: none;
    }
    h3 {
      margin: 0;
      font-size: var(--bino-font-size-sm);
      font-weight: 600;
      text-transform: uppercase;
      letter-spacing: 0.05em;
      color: var(--bino-primary);
    }
    .sitemap {
      border-bottom: 1px solid var(--bino-border);
      padding-bottom: var(--bino-space-md);
      margin-bottom: var(--bino-space-sm);
    }
    .route-list {
      list-style: none;
      margin: var(--bino-space-sm) 0 0 0;
      padding: 0;
      display: flex;
      flex-direction: column;
      gap: var(--bino-space-xs);
    }
    .route-list li a {
      display: flex;
      align-items: center;
      min-height: 44px;
      padding: var(--bino-space-sm) 0.75rem;
      border-radius: var(--bino-radius);
      text-decoration: none;
      color: var(--bino-text-muted);
      font-size: var(--bino-font-size-md);
      transition: background var(--bino-transition-fast);
      -webkit-tap-highlight-color: transparent;
    }
    .route-list li a:hover {
      background: var(--bino-surface-hover);
    }
    .route-list li.active a {
      background: var(--bino-surface-active);
      color: var(--bino-active-text);
      font-weight: 500;
    }
    .param-group {
      display: flex;
      flex-direction: column;
      gap: 0.375rem;
    }
    .param-group.missing {
      background: var(--bino-error-bg);
      border: 1px solid var(--bino-error-border);
      border-radius: var(--bino-radius);
      padding: 0.75rem;
      margin: -0.25rem;
    }
    .param-group.missing .param-label {
      color: var(--bino-error);
    }
    .param-label {
      font-size: var(--bino-font-size-base);
      font-weight: 500;
      color: var(--bino-text-muted);
    }
    .param-label .required {
      color: var(--bino-error);
      margin-left: 2px;
    }
    .param-desc {
      font-size: var(--bino-font-size-sm);
      color: var(--bino-text-secondary);
      margin: 0;
    }
    .param-options-failed,
    .param-error {
      color: var(--bino-error);
    }
    .param-input {
      padding: var(--bino-space-sm) 0.75rem;
      border: 1px solid var(--bino-border-light);
      border-radius: var(--bino-radius);
      font-size: var(--bino-font-size-md);
      font-family: inherit;
      transition: border-color var(--bino-transition-fast), box-shadow var(--bino-transition-fast);
    }
    .param-input:focus {
      outline: none;
      border-color: var(--bino-primary);
      box-shadow: 0 0 0 3px var(--bino-primary-ring);
    }
    .param-input.invalid {
      border-color: var(--bino-error);
    }
    .param-select {
      appearance: none;
      background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='12' height='12' viewBox='0 0 12 12'%3E%3Cpath fill='%236b777d' d='M3 5l3 3 3-3'/%3E%3C/svg%3E");
      background-repeat: no-repeat;
      background-position: right 0.75rem center;
      padding-right: 2rem;
      cursor: pointer;
    }
    .range-slider-container {
      display: flex;
      flex-direction: column;
      gap: var(--bino-space-sm);
    }
    .range-values {
      display: flex;
      justify-content: space-between;
      align-items: center;
      font-size: var(--bino-font-size-base);
      color: var(--bino-text-muted);
      font-weight: 500;
    }
    .range-value {
      background: var(--bino-surface-hover);
      padding: var(--bino-space-xs) var(--bino-space-sm);
      border-radius: 4px;
      min-width: 3rem;
      text-align: center;
    }
    .range-sep {
      color: var(--bino-text-secondary);
      font-size: var(--bino-font-size-md);
    }
    .dual-range {
      position: relative;
      height: 1.5rem;
    }
    .range-slider {
      position: absolute;
      width: 100%;
      height: 6px;
      top: 50%;
      transform: translateY(-50%);
      -webkit-appearance: none;
      appearance: none;
      background: transparent;
      pointer-events: none;
      padding: 0;
      border: none;
      margin: 0;
    }
    .range-min { z-index: 1; }
    .range-max { z-index: 2; }
    .range-slider::-webkit-slider-runnable-track {
      width: 100%;
      height: 6px;
      background: var(--bino-border);
      border-radius: 3px;
    }
    .range-slider::-webkit-slider-thumb {
      -webkit-appearance: none;
      appearance: none;
      width: 18px;
      height: 18px;
      background: var(--bino-surface);
      border: 2px solid var(--bino-primary);
      border-radius: 50%;
      cursor: pointer;
      pointer-events: auto;
      margin-top: -6px;
      box-shadow: var(--bino-shadow-header);
    }
    .range-slider::-moz-range-track {
      width: 100%;
      height: 6px;
      background: var(--bino-border);
      border-radius: 3px;
    }
    .range-slider::-moz-range-thumb {
      width: 14px;
      height: 14px;
      background: var(--bino-surface);
      border: 2px solid var(--bino-primary);
      border-radius: 50%;
      cursor: pointer;
      pointer-events: auto;
      box-shadow: var(--bino-shadow-header);
    }
    input[type="date"].param-input,
    input[type="datetime-local"].param-input {
      cursor: pointer;
    }
    input[type="number"].param-input {
      -moz-appearance: textfield;
    }
    input[type="number"].param-input::-webkit-outer-spin-button,
    input[type="number"].param-input::-webkit-inner-spin-button {
      -webkit-appearance: none;
      margin: 0;
    }
    .apply-btn {
      padding: 0.625rem var(--bino-space-md);
      background: var(--bino-accent);
      color: var(--bino-on-accent);
      border: 1px solid var(--bino-accent-strong);
      border-radius: var(--bino-radius);
      font-size: var(--bino-font-size-md);
      font-weight: 500;
      cursor: pointer;
      transition: background var(--bino-transition-fast);
    }
    .apply-btn:hover {
      background: var(--bino-accent-strong);
    }
    .apply-btn:disabled {
      background: var(--bino-gray-400);
      border-color: var(--bino-gray-400);
      cursor: not-allowed;
    }
    @media (pointer: coarse) {
      .param-input,
      .param-select {
        /* 16px prevents the iOS focus auto-zoom */
        font-size: 16px;
        min-height: 44px;
      }
      .apply-btn {
        min-height: 44px;
      }
      .range-slider::-webkit-slider-thumb {
        width: 24px;
        height: 24px;
        margin-top: -9px;
      }
      .range-slider::-moz-range-thumb {
        width: 20px;
        height: 20px;
      }
    }
    @media print {
      :host {
        display: none !important;
      }
    }
  `;constructor(){super(),this.routes={},this.queryParams=[],this.missingParams=[],this.currentPath="/",this.mode="pinned",this.open=!0,this._loading=!1}focusFirst(){var e=this;this.updateComplete.then(function(){var t=e.renderRoot.querySelector(".route-list a, .param-input, .apply-btn");t&&t.focus()})}willUpdate(e){e.has("open")&&(this.inert=!this.open)}updateConfig(e){e.routes!==void 0&&(this.routes=e.routes),e.queryParams!==void 0&&(this.queryParams=e.queryParams),e.missingParams!==void 0&&(this.missingParams=e.missingParams),e.currentPath!==void 0&&(this.currentPath=e.currentPath)}setLoading(e){this._loading=e}render(){var e=Object.keys(this.routes).sort(),t=e.length>0,r=this.queryParams.length>0;this.hidden=!t&&!r;var n=new URLSearchParams(window.location.search);return M`
      ${t?this._renderNavigation(e):""}
      ${r?this._renderParams(n):""}
    `}_renderNavigation(e){return M`
      <div class="sitemap">
        <h3>Navigation</h3>
        <ul class="route-list">
          ${e.map(t=>{var r=this.routes[t]||t,n=t===this.currentPath;return M`
              <li class=${n?"active":""}>
                <a href=${t} @click=${o=>this._onRouteClick(o,t)}>${r}</a>
              </li>
            `})}
        </ul>
      </div>
    `}_renderParams(e){return M`
      <h3>Parameters</h3>
      ${this.queryParams.map(t=>this._renderParamGroup(t,e))}
      <button type="button" class="apply-btn"
        ?disabled=${this._loading}
        @click=${this._onApply}>
        ${this._loading?"Loading...":"Apply"}
      </button>
    `}_renderParamGroup(e,t){var r=t.get(e.name),n=null;e.type==="number_range"&&(n=t.get(e.name+"_max")),r===null&&e.default!==void 0&&e.default!==null&&(r=e.default),r=r||"",n=n||"";var o=this.missingParams.indexOf(e.name)!==-1,l="param-"+e.name,m=[e.description?l+"-desc":"",e.optionsFailed?l+"-options":"",o?l+"-error":""].filter(Boolean).join(" ");return M`
      <div class="param-group ${o?"missing":""}">
        <label class="param-label" for=${l}>
          ${e.name}${e.required?M`<span class="required" aria-hidden="true">*</span>`:""}
        </label>
        ${e.description?M`<p class="param-desc" id="${l}-desc">${e.description}</p>`:""}
        ${e.optionsFailed?M`<p class="param-desc param-options-failed" id="${l}-options">Options could not be loaded.</p>`:""}
        ${this._buildInput(e,r,n,o,m)}
        <p class="param-desc param-error" id="${l}-error" ?hidden=${ce(!o)}>${St}</p>
      </div>
    `}_buildInput(e,t,r,n,o){var l=e.type||"string",m=e.options||{},p=n?" invalid":"",_="param-"+e.name,x=ce(n?"true":"false"),y=ce(o),f=e.required?"true":P;switch(l){case"number":return M`<input type="number"
          class="param-input${p}" id=${_}
          name=${e.name} .value=${t}
          data-required=${e.required} data-param=${e.name}
          aria-required=${f} aria-invalid=${x} aria-describedby=${y}
          placeholder=${e.default!=null?String(e.default):""}
          min=${m.min??""} max=${m.max??""} step=${m.step??""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;case"number_range":{var A=m.min!==void 0?m.min:0,$=m.max!==void 0?m.max:100,E=m.step!==void 0?m.step:1,w=t!==""?parseFloat(t):A,g=r!==""?parseFloat(r):$;return M`
          <div class="range-slider-container">
            <div class="range-values">
              <span class="range-value" id="range-min-${e.name}">${w}</span>
              <span class="range-sep">\u2013</span>
              <span class="range-value" id="range-max-${e.name}">${g}</span>
            </div>
            <div class="dual-range">
              <input type="range" class="param-input range-slider range-min${p}"
                id=${_} aria-label="${e.name} minimum"
                name=${e.name} .value=${String(w)}
                min=${A} max=${$} step=${E}
                data-required=${e.required} data-param=${e.name}
                aria-invalid=${x} aria-describedby=${y}
                @input=${this._onRangeInput}>
              <input type="range" class="param-input range-slider range-max"
                id="${_}-max" aria-label="${e.name} maximum"
                name="${e.name}_max" .value=${String(g)}
                min=${A} max=${$} step=${E}
                data-required="false" data-param=${e.name}
                aria-describedby=${y}
                @input=${this._onRangeInput}>
            </div>
          </div>`}case"select":return M`
          <select class="param-input param-select${p}" id=${_}
            name=${e.name} data-required=${e.required} data-param=${e.name}
            aria-required=${f} aria-invalid=${x} aria-describedby=${y}
            @keypress=${this._onKeypress} @input=${this._onInputChange}>
            ${e.required?"":M`<option value="">-- Select --</option>`}
            ${(m.items||[]).map(d=>M`
              <option value=${d.value} ?selected=${t===d.value}>
                ${d.label||d.value}
              </option>
            `)}
          </select>`;case"date":return M`<input type="date" class="param-input${p}" id=${_}
          name=${e.name} .value=${t}
          data-required=${e.required} data-param=${e.name}
          aria-required=${f} aria-invalid=${x} aria-describedby=${y}
          placeholder=${e.default!=null?String(e.default):""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;case"date_time":return M`<input type="datetime-local" class="param-input${p}" id=${_}
          name=${e.name} .value=${t}
          data-required=${e.required} data-param=${e.name}
          aria-required=${f} aria-invalid=${x} aria-describedby=${y}
          placeholder=${e.default!=null?String(e.default):""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;default:return M`<input type="text" class="param-input${p}" id=${_}
          name=${e.name} .value=${t}
          data-required=${e.required} data-param=${e.name}
          aria-required=${f} aria-invalid=${x} aria-describedby=${y}
          placeholder=${e.default!=null?String(e.default):""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`}}updated(){this._setupRangeSliders()}_setupRangeSliders(){var e=this;this.renderRoot.querySelectorAll(".dual-range").forEach(function(t){var r=t.querySelector(".range-min"),n=t.querySelector(".range-max");if(!r||!n||r._rangeSetup)return;r._rangeSetup=!0;var o=e.renderRoot.getElementById("range-min-"+r.name),l=e.renderRoot.getElementById("range-max-"+n.name);function m(){var p=parseFloat(r.value),_=parseFloat(n.value);p>_&&(this===r?(r.value=_,p=_):(n.value=p,_=p)),o&&(o.textContent=r.value),l&&(l.textContent=n.value)}r.addEventListener("input",m),n.addEventListener("input",m)})}_onRouteClick(e,t){e.preventDefault(),this.dispatchEvent(new CustomEvent("bino-navigate",{detail:{path:t},bubbles:!0,composed:!0}))}_onKeypress(e){e.key==="Enter"&&this._onApply()}_onInputChange(e){this._setInvalid(e.target.dataset.param,!1)}_setInvalid(e,t){var r="param-"+e+"-error",n=this.renderRoot.getElementById(r);if(n){var o=n.closest(".param-group");t||o.classList.remove("missing"),n.hidden=!t,o.querySelectorAll(".param-input").forEach(function(l){var m=(l.getAttribute("aria-describedby")||"").split(" ").filter(function(p){return p&&p!==r});t&&m.push(r),l.setAttribute("aria-describedby",m.join(" ")),t?l.dataset.required==="true"&&(l.classList.add("invalid"),l.setAttribute("aria-invalid","true")):(l.classList.remove("invalid"),l.setAttribute("aria-invalid","false"))})}}_onRangeInput(e){this._onInputChange(e)}_onApply(){var e=this,t=this.renderRoot.querySelectorAll(".param-input"),r=new URLSearchParams,n=!0,o={};t.forEach(function(l){var m=l.name,p=l.value.trim(),_=l.dataset.required==="true";_&&!p?(o[l.dataset.param]=!0,n=!1):p&&r.set(m,p)}),t.forEach(function(l){e._setInvalid(l.dataset.param,!!o[l.dataset.param])}),n&&this.dispatchEvent(new CustomEvent("bino-apply-params",{detail:{params:r},bubbles:!0,composed:!0}))}};customElements.define("bino-control-panel",xe);var F=window.__binoServeConfig||{},he=F.routes||{},ue=F.queryParams||[],j=F.missingParams||[],Q=F.currentPath||"/",nt=F.currentURL||"/",Ee=F.initialContextBase64||"",Ce=class extends R{static properties={narrow:{type:Boolean,reflect:!0},sidebarOpen:{type:Boolean,reflect:!0,attribute:"sidebar-open"},chromeless:{type:Boolean,reflect:!0}};static styles=W`
    :host {
      display: flex;
      width: 100%;
      height: 100%;
    }
    #outlet {
      flex: 1;
      min-width: 0;
      overflow: auto;
      -webkit-overflow-scrolling: touch;
      overscroll-behavior: contain;
    }
    :host([narrow][sidebar-open]) #outlet {
      overflow: hidden;
    }
    #sidebar-toggle {
      position: fixed;
      top: calc(var(--bino-space-sm) + env(safe-area-inset-top, 0px));
      left: calc(var(--bino-space-sm) + env(safe-area-inset-left, 0px));
      width: 44px;
      height: 44px;
      z-index: var(--bino-z-modal);
      display: flex;
      align-items: center;
      justify-content: center;
      padding: 0;
      border: 1px solid var(--bino-border);
      border-radius: var(--bino-radius);
      background: var(--bino-surface);
      color: var(--bino-text-muted);
      box-shadow: var(--bino-shadow-header);
      cursor: pointer;
      -webkit-tap-highlight-color: transparent;
    }
    #sidebar-toggle:hover {
      background: var(--bino-surface-hover);
    }
    :host([chromeless]) #sidebar-toggle {
      display: none;
    }
    #scrim {
      position: fixed;
      inset: 0;
      background: var(--bino-scrim);
      z-index: var(--bino-z-panel);
      opacity: 0;
      pointer-events: none;
      transition: opacity var(--bino-transition-normal);
    }
    :host([narrow][sidebar-open]) #scrim {
      opacity: 1;
      pointer-events: auto;
    }
    @media print {
      #sidebar-toggle,
      #scrim {
        display: none !important;
      }
    }
  `;constructor(){super(),this.narrow=!1,this.sidebarOpen=!0,this.chromeless=!1}render(){return M`
      <bino-control-panel id="panel"></bino-control-panel>
      <div id="outlet"><slot></slot></div>
      <div id="scrim" @click=${this._closeSidebar}></div>
      <button id="sidebar-toggle" type="button"
        aria-controls="panel"
        aria-expanded=${this.sidebarOpen?"true":"false"}
        aria-label=${this.sidebarOpen?"Close sidebar":"Open sidebar"}
        @click=${this._toggleSidebar}>
        ${this.sidebarOpen?M`<svg width="20" height="20" viewBox="0 0 20 20" fill="none" aria-hidden="true">
              <path d="M5 5l10 10M15 5L5 15" stroke="currentColor" stroke-width="1.75" stroke-linecap="round"/>
            </svg>`:M`<svg width="20" height="20" viewBox="0 0 20 20" fill="none" aria-hidden="true">
              <path d="M3.5 5.5h13M3.5 10h13M3.5 14.5h13" stroke="currentColor" stroke-width="1.75" stroke-linecap="round"/>
            </svg>`}
      </button>
    `}firstUpdated(){this._controlPanel=this.renderRoot.querySelector("bino-control-panel"),this._outlet=this.renderRoot.getElementById("outlet"),this._fit=et(this._outlet),this._controlPanel&&this._controlPanel.updateConfig({routes:he,queryParams:ue,missingParams:j,currentPath:Q}),this._syncChrome(),this._mq=window.matchMedia("(min-width: 1024px)"),this._mq.addEventListener("change",this._syncMode.bind(this)),this._syncMode(),document.addEventListener("keydown",this._onKeydown.bind(this)),this.addEventListener("bino-apply-params",this._onApplyParams.bind(this)),this.addEventListener("bino-navigate",this._onNavigate.bind(this)),this._initContent()}_syncMode(){var e=this._mq.matches;this.narrow=!e,this.sidebarOpen=e,this._controlPanel&&(this._controlPanel.mode=e?"pinned":"drawer",this._controlPanel.open=this.sidebarOpen)}_syncChrome(){this.chromeless=Object.keys(he).length===0&&ue.length===0}_toggleSidebar(){this.sidebarOpen=!this.sidebarOpen,this._controlPanel&&(this._controlPanel.open=this.sidebarOpen,this.narrow&&this.sidebarOpen&&this._controlPanel.focusFirst())}_closeSidebar(){if(this.sidebarOpen){this.sidebarOpen=!1,this._controlPanel&&(this._controlPanel.open=!1);var e=this.renderRoot.getElementById("sidebar-toggle");e&&e.focus()}}_onKeydown(e){e.key==="Escape"&&this.narrow&&this.sidebarOpen&&this._closeSidebar()}_initContent(){if(j&&j.length>0){document.readyState==="loading"?document.addEventListener("DOMContentLoaded",this._showMissingParamsMessage.bind(this)):this._showMissingParamsMessage();return}var e=this;Promise.resolve().then(()=>(we(),Ze)).then(function(t){t.waitForEngine().then(function(){e._injectInitialContent()})})}_injectInitialContent(){if(Ee){var e=le(Ee),t=new DOMParser;Se(e,t),Ee=null,this._fit.rebind()}}_showMissingParamsMessage(){var e=document.querySelector("bn-context");e&&e.remove();var t=this.querySelector(".bino-missing-params-banner");t&&t.remove();var r=document.createElement("div");r.className="bino-missing-params-banner",r.innerHTML='<div class="bino-missing-icon">\u26A0</div><div class="bino-missing-text"><strong>Required parameters missing</strong><p>Please fill in the required fields marked with <span class="required">*</span> to view the report.</p></div>',this.appendChild(r)}_onApplyParams(e){this.narrow&&this._closeSidebar();var t=e.detail.params,r=Q,n=t.toString();n&&(r+="?"+n),this._navigateTo(r)}_onNavigate(e){this.narrow&&this._closeSidebar();var t=e.detail.path;this._navigateTo(t)}_navigateTo(e){this._loadContent(e,!0)}_loadContent(e,t){var r=this,n=this._loadSeq=(this._loadSeq||0)+1;t||(this._urlAhead=!0);var o=document.querySelector("bn-context");o&&(o.style.opacity="0.5"),this._controlPanel&&this._controlPanel.setLoading(!0);var l=new DOMParser;fetch(e,{headers:{"X-Requested-With":"bino-serve"}}).then(function(m){if(!m.ok)throw new Error("HTTP "+m.status);return m.text()}).then(function(m){if(n===r._loadSeq){var p=l.parseFromString(m,"text/html"),_=p.getElementById("bino-serve-config");if(!_)throw new Error("no config script in response");var x=_.textContent,y=x.match(/window\.__binoServeConfig\s*=\s*(\{[\s\S]*\})\s*;?\s*$/),f={};if(y&&y[1])try{f=JSON.parse(y[1])}catch(u){console.error("bino: failed to parse config",u)}var A=f.missingParams||[],$=f.queryParams||[],E=f.currentPath||Q,w=f.initialContextBase64||"";j=A,ue=$,Q=E;var g=document.querySelector("bn-context");if(w){var d=le(w),h=l.parseFromString(d,"text/html"),s=h.querySelector("bn-context");if(s){if(g)g.replaceWith(s);else{var a=r.querySelector(".bino-missing-params-banner");a&&a.remove(),r.appendChild(s)}r._fit.rebind(),r._outlet.scrollTop=0}}else j.length>0&&(g&&g.remove(),r._showMissingParamsMessage(),r._outlet.scrollTop=0);var c=p.querySelector("title");c&&(document.title=c.textContent),r._controlPanel&&(r._controlPanel.updateConfig({routes:he,queryParams:ue,missingParams:j,currentPath:Q}),r._controlPanel.setLoading(!1)),r._syncChrome(),t&&history.pushState({url:e},"",e),r._urlAhead=!1}}).catch(function(m){if(n===r._loadSeq){if(console.error("bino: navigation failed",m),r._controlPanel&&r._controlPanel.setLoading(!1),t&&!r._urlAhead){o&&(o.style.opacity="1"),alert("Failed to load: "+m.message);return}r._showLoadError(m.message),r._urlAhead=!1}})}_showLoadError(e){var t=document.querySelector("bn-context");t&&t.remove();var r=this.querySelector(".bino-missing-params-banner");r&&r.remove();var n=document.createElement("div");n.className="bino-missing-params-banner",n.innerHTML='<div class="bino-missing-icon">\u26A0</div><div class="bino-missing-text"><strong>Failed to load this page</strong><p></p></div>',n.querySelector("p").textContent=e,this.appendChild(n),this._outlet.scrollTop=0}};customElements.define("bino-serve-shell",Ce);document.addEventListener("click",function(i){var e=i.target.closest("a[href]");if(e){var t=e.getAttribute("href");if(!(!t||t.startsWith("http")||t.startsWith("//")||t.startsWith("#"))){var r=new URL(t,window.location.origin),n=r.pathname;if(he.hasOwnProperty(n)){i.preventDefault();var o=document.querySelector("bino-serve-shell");o&&o._navigateTo(n+r.search)}}}});window.addEventListener("popstate",function(i){if(i.state&&i.state.url){var e=document.querySelector("bino-serve-shell");e&&e._loadContent(i.state.url,!1)}});history.state||history.replaceState({url:nt},"",nt);
/*! Bundled license information:

@lit/reactive-element/css-tag.js:
  (**
   * @license
   * Copyright 2019 Google LLC
   * SPDX-License-Identifier: BSD-3-Clause
   *)

@lit/reactive-element/reactive-element.js:
lit-html/lit-html.js:
lit-element/lit-element.js:
lit-html/directive.js:
  (**
   * @license
   * Copyright 2017 Google LLC
   * SPDX-License-Identifier: BSD-3-Clause
   *)

lit-html/is-server.js:
  (**
   * @license
   * Copyright 2022 Google LLC
   * SPDX-License-Identifier: BSD-3-Clause
   *)

lit-html/directive-helpers.js:
lit-html/directives/live.js:
  (**
   * @license
   * Copyright 2020 Google LLC
   * SPDX-License-Identifier: BSD-3-Clause
   *)
*/
