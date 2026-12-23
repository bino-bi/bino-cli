var Ge=Object.defineProperty;var we=(n,e,t)=>()=>{if(t)throw t[0];try{return n&&(e=n(n=0)),e}catch(r){throw t=[r],r}};var Ye=(n,e)=>{for(var t in e)Ge(n,t,{get:e[t],enumerable:!0})};var Fe,je=we(()=>{Fe=(function(){"use strict";let n=()=>{},e={morphStyle:"outerHTML",callbacks:{beforeNodeAdded:n,afterNodeAdded:n,beforeNodeMorphed:n,afterNodeMorphed:n,beforeNodeRemoved:n,afterNodeRemoved:n,beforeAttributeUpdated:n},head:{style:"merge",shouldPreserve:f=>f.getAttribute("im-preserve")==="true",shouldReAppend:f=>f.getAttribute("im-re-append")==="true",shouldRemove:n,afterHeadMorphed:n},restoreFocus:!0};function t(f,A,y={}){f=x(f);let E=$(A),w=_(f,E,y),b=i(w,()=>h(w,f,E,l=>l.morphStyle==="innerHTML"?(o(l,f,E),Array.from(f.childNodes)):r(l,f,E)));return w.pantry.remove(),b}function r(f,A,y){let E=$(A);return o(f,E,y,A,A.nextSibling),Array.from(E.childNodes)}function i(f,A){if(!f.config.restoreFocus)return A();let y=document.activeElement;if(!(y instanceof HTMLInputElement||y instanceof HTMLTextAreaElement))return A();let{id:E,selectionStart:w,selectionEnd:b}=y,l=A();return E&&E!==document.activeElement?.getAttribute("id")&&(y=f.target.querySelector(`[id="${E}"]`),y?.focus()),y&&!y.selectionEnd&&b&&y.setSelectionRange(w,b),l}let o=(function(){function f(s,a,c,u=null,v=null){a instanceof HTMLTemplateElement&&c instanceof HTMLTemplateElement&&(a=a.content,c=c.content),u||=a.firstChild;for(let g of c.childNodes){if(u&&u!=v){let C=y(s,g,u,v);if(C){C!==u&&w(s,u,C),d(C,g,s),u=C.nextSibling;continue}}if(g instanceof Element){let C=g.getAttribute("id");if(s.persistentIds.has(C)){let T=b(a,C,u,s);d(T,g,s),u=T.nextSibling;continue}}let S=A(a,g,u,s);S&&(u=S.nextSibling)}for(;u&&u!=v;){let g=u;u=u.nextSibling,E(s,g)}}function A(s,a,c,u){if(u.callbacks.beforeNodeAdded(a)===!1)return null;if(u.idMap.has(a)){let v=document.createElement(a.tagName);return s.insertBefore(v,c),d(v,a,u),u.callbacks.afterNodeAdded(v),v}else{let v=document.importNode(a,!0);return s.insertBefore(v,c),u.callbacks.afterNodeAdded(v),v}}let y=(function(){function s(u,v,g,S){let C=null,T=v.nextSibling,Se=0,k=g;for(;k&&k!=S;){if(c(k,v)){if(a(u,k,v))return k;C===null&&(u.idMap.has(k)||(C=k))}if(C===null&&T&&c(k,T)&&(Se++,T=T.nextSibling,Se>=2&&(C=void 0)),u.activeElementAndParents.includes(k))break;k=k.nextSibling}return C||null}function a(u,v,g){let S=u.idMap.get(v),C=u.idMap.get(g);if(!C||!S)return!1;for(let T of S)if(C.has(T))return!0;return!1}function c(u,v){let g=u,S=v;return g.nodeType===S.nodeType&&g.tagName===S.tagName&&(!g.getAttribute?.("id")||g.getAttribute?.("id")===S.getAttribute?.("id"))}return s})();function E(s,a){if(s.idMap.has(a))p(s.pantry,a,null);else{if(s.callbacks.beforeNodeRemoved(a)===!1)return;a.parentNode?.removeChild(a),s.callbacks.afterNodeRemoved(a)}}function w(s,a,c){let u=a;for(;u&&u!==c;){let v=u;u=u.nextSibling,E(s,v)}return u}function b(s,a,c,u){let v=u.target.getAttribute?.("id")===a&&u.target||u.target.querySelector(`[id="${a}"]`)||u.pantry.querySelector(`[id="${a}"]`);return l(v,u),p(s,v,c),v}function l(s,a){let c=s.getAttribute("id");for(;s=s.parentNode;){let u=a.idMap.get(s);u&&(u.delete(c),u.size||a.idMap.delete(s))}}function p(s,a,c){if(s.moveBefore)try{s.moveBefore(a,c)}catch{s.insertBefore(a,c)}else s.insertBefore(a,c)}return f})(),d=(function(){function f(l,p,s){return s.ignoreActive&&l===document.activeElement?null:(s.callbacks.beforeNodeMorphed(l,p)===!1||(l instanceof HTMLHeadElement&&s.head.ignore||(l instanceof HTMLHeadElement&&s.head.style!=="morph"?m(l,p,s):(A(l,p,s),b(l,s)||o(s,l,p))),s.callbacks.afterNodeMorphed(l,p)),l)}function A(l,p,s){let a=p.nodeType;if(a===1){let c=l,u=p,v=c.attributes,g=u.attributes;for(let S of g)w(S.name,c,"update",s)||c.getAttribute(S.name)!==S.value&&c.setAttribute(S.name,S.value);for(let S=v.length-1;0<=S;S--){let C=v[S];if(C&&!u.hasAttribute(C.name)){if(w(C.name,c,"remove",s))continue;c.removeAttribute(C.name)}}b(c,s)||y(c,u,s)}(a===8||a===3)&&l.nodeValue!==p.nodeValue&&(l.nodeValue=p.nodeValue)}function y(l,p,s){if(l instanceof HTMLInputElement&&p instanceof HTMLInputElement&&p.type!=="file"){let a=p.value,c=l.value;E(l,p,"checked",s),E(l,p,"disabled",s),p.hasAttribute("value")?c!==a&&(w("value",l,"update",s)||(l.setAttribute("value",a),l.value=a)):w("value",l,"remove",s)||(l.value="",l.removeAttribute("value"))}else if(l instanceof HTMLOptionElement&&p instanceof HTMLOptionElement)E(l,p,"selected",s);else if(l instanceof HTMLTextAreaElement&&p instanceof HTMLTextAreaElement){let a=p.value,c=l.value;if(w("value",l,"update",s))return;a!==c&&(l.value=a),l.firstChild&&l.firstChild.nodeValue!==a&&(l.firstChild.nodeValue=a)}}function E(l,p,s,a){let c=p[s],u=l[s];if(c!==u){let v=w(s,l,"update",a);v||(l[s]=p[s]),c?v||l.setAttribute(s,""):w(s,l,"remove",a)||l.removeAttribute(s)}}function w(l,p,s,a){return l==="value"&&a.ignoreActiveValue&&p===document.activeElement?!0:a.callbacks.beforeAttributeUpdated(l,p,s)===!1}function b(l,p){return!!p.ignoreActiveValue&&l===document.activeElement&&l!==document.body}return f})();function h(f,A,y,E){if(f.head.block){let w=A.querySelector("head"),b=y.querySelector("head");if(w&&b){let l=m(w,b,f);return Promise.all(l).then(()=>{let p=Object.assign(f,{head:{block:!1,ignore:!0}});return E(p)})}}return E(f)}function m(f,A,y){let E=[],w=[],b=[],l=[],p=new Map;for(let a of A.children)p.set(a.outerHTML,a);for(let a of f.children){let c=p.has(a.outerHTML),u=y.head.shouldReAppend(a),v=y.head.shouldPreserve(a);c||v?u?w.push(a):(p.delete(a.outerHTML),b.push(a)):y.head.style==="append"?u&&(w.push(a),l.push(a)):y.head.shouldRemove(a)!==!1&&w.push(a)}l.push(...p.values());let s=[];for(let a of l){let c=document.createRange().createContextualFragment(a.outerHTML).firstChild;if(y.callbacks.beforeNodeAdded(c)!==!1){if("href"in c&&c.href||"src"in c&&c.src){let u,v=new Promise(function(g){u=g});c.addEventListener("load",function(){u()}),s.push(v)}f.appendChild(c),y.callbacks.afterNodeAdded(c),E.push(c)}}for(let a of w)y.callbacks.beforeNodeRemoved(a)!==!1&&(f.removeChild(a),y.callbacks.afterNodeRemoved(a));return y.head.afterHeadMorphed(f,{added:E,kept:b,removed:w}),s}let _=(function(){function f(s,a,c){let{persistentIds:u,idMap:v}=l(s,a),g=A(c),S=g.morphStyle||"outerHTML";if(!["innerHTML","outerHTML"].includes(S))throw`Do not understand how to morph style ${S}`;return{target:s,newContent:a,config:g,morphStyle:S,ignoreActive:g.ignoreActive,ignoreActiveValue:g.ignoreActiveValue,restoreFocus:g.restoreFocus,idMap:v,persistentIds:u,pantry:y(),activeElementAndParents:E(s),callbacks:g.callbacks,head:g.head}}function A(s){let a=Object.assign({},e);return Object.assign(a,s),a.callbacks=Object.assign({},e.callbacks,s.callbacks),a.head=Object.assign({},e.head,s.head),a}function y(){let s=document.createElement("div");return s.hidden=!0,document.body.insertAdjacentElement("afterend",s),s}function E(s){let a=[],c=document.activeElement;if(c?.tagName!=="BODY"&&s.contains(c))for(;c&&(a.push(c),c!==s);)c=c.parentElement;return a}function w(s){let a=Array.from(s.querySelectorAll("[id]"));return s.getAttribute?.("id")&&a.push(s),a}function b(s,a,c,u){for(let v of u){let g=v.getAttribute("id");if(a.has(g)){let S=v;for(;S;){let C=s.get(S);if(C==null&&(C=new Set,s.set(S,C)),C.add(g),S===c)break;S=S.parentElement}}}}function l(s,a){let c=w(s),u=w(a),v=p(c,u),g=new Map;b(g,v,s,c);let S=a.__idiomorphRoot||a;return b(g,v,S,u),{persistentIds:v,idMap:g}}function p(s,a){let c=new Set,u=new Map;for(let{id:g,tagName:S}of s)u.has(g)?c.add(g):u.set(g,S);let v=new Set;for(let{id:g,tagName:S}of a)v.has(g)?c.add(g):u.get(g)===S&&v.add(g);for(let g of c)v.delete(g);return v}return f})(),{normalizeElement:x,normalizeParent:$}=(function(){let f=new WeakSet;function A(b){return b instanceof Document?b.documentElement:b}function y(b){if(b==null)return document.createElement("div");if(typeof b=="string")return y(w(b));if(f.has(b))return b;if(b instanceof Node){if(b.parentNode)return new E(b);{let l=document.createElement("div");return l.append(b),l}}else{let l=document.createElement("div");for(let p of[...b])l.append(p);return l}}class E{constructor(l){this.originalNode=l,this.realParentNode=l.parentNode,this.previousSibling=l.previousSibling,this.nextSibling=l.nextSibling}get childNodes(){let l=[],p=this.previousSibling?this.previousSibling.nextSibling:this.realParentNode.firstChild;for(;p&&p!=this.nextSibling;)l.push(p),p=p.nextSibling;return l}querySelectorAll(l){return this.childNodes.reduce((p,s)=>{if(s instanceof Element){s.matches(l)&&p.push(s);let a=s.querySelectorAll(l);for(let c=0;c<a.length;c++)p.push(a[c])}return p},[])}insertBefore(l,p){return this.realParentNode.insertBefore(l,p)}moveBefore(l,p){return this.realParentNode.moveBefore(l,p)}get __idiomorphRoot(){return this.originalNode}}function w(b){let l=new DOMParser,p=b.replace(/<svg(\s[^>]*>|>)([\s\S]*?)<\/svg>/gim,"");if(p.match(/<\/html>/)||p.match(/<\/head>/)||p.match(/<\/body>/)){let s=l.parseFromString(b,"text/html");if(p.match(/<\/html>/))return f.add(s),s;{let a=s.firstChild;return a&&f.add(a),a}}else{let a=l.parseFromString("<body><template>"+b+"</template></body>","text/html").body.querySelector("template").content;return f.add(a),a}}return{normalizeElement:A,normalizeParent:y}})();return{morph:t,defaults:e}})()});var Ke={};Ye(Ke,{appBase:()=>We,decodeBase64:()=>re,escapeHtml:()=>ut,normalizePath:()=>Ve,swapContext:()=>be,viewPath:()=>ht,waitForEngine:()=>pt});function re(n){if(!n)return"";try{return new TextDecoder("utf-8").decode(Uint8Array.from(atob(n),function(e){return e.charCodeAt(0)}))}catch(e){return console.error("bino: decode failed",e),""}}function ut(n){var e=document.createElement("div");return e.textContent=n,e.innerHTML}function Ve(n){return n?n.charAt(0)==="/"?n:"/"+n:"/"}function We(){var n=document.querySelector("base");if(!n||!n.href)return"";var e=new URL(n.href,window.location.href).pathname;return e==="/"?"":e.replace(/\/+$/,"")}function ht(){var n=We(),e=window.location.pathname||"/";return n&&(e===n||e.indexOf(n+"/")===0)&&(e=e.slice(n.length)),Ve(e)}function pt(){return customElements.get("bn-context")?Promise.resolve():customElements.whenDefined("bn-context")}function be(n,e){if(!n)return console.debug("bino: swapContext skipped - empty html"),!1;e||(e=new DOMParser);var t=e.parseFromString(n,"text/html"),r=t.querySelector("bn-context"),i=document.querySelector("bn-context");return r?i?(ft(i,r),Fe.morph(i,r.innerHTML,{morphStyle:"innerHTML",callbacks:{beforeAttributeUpdated:function(o,d,h){if(o==="class"&&d.tagName&&d.tagName.includes("-"))return!1}}}),!0):(console.debug("bino: swapContext skipped - live DOM has no <bn-context>"),!1):(console.debug("bino: swapContext skipped - incoming HTML has no <bn-context>"),!1)}function ft(n,e){for(var t=0;t<e.attributes.length;t++){var r=e.attributes[t];r.name!=="class"&&n.getAttribute(r.name)!==r.value&&n.setAttribute(r.name,r.value)}for(var i=n.attributes.length-1;i>=0;i--){var o=n.attributes[i].name;o!=="class"&&(e.hasAttribute(o)||n.removeAttribute(o))}}var ye=we(()=>{je()});var Q=globalThis,Z=Q.ShadowRoot&&(Q.ShadyCSS===void 0||Q.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,se=Symbol(),xe=new WeakMap,F=class{constructor(e,t,r){if(this._$cssResult$=!0,r!==se)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(Z&&e===void 0){let r=t!==void 0&&t.length===1;r&&(e=xe.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),r&&xe.set(t,e))}return e}toString(){return this.cssText}},Ee=n=>new F(typeof n=="string"?n:n+"",void 0,se),j=(n,...e)=>{let t=n.length===1?n[0]:e.reduce((r,i,o)=>r+(d=>{if(d._$cssResult$===!0)return d.cssText;if(typeof d=="number")return d;throw Error("Value passed to 'css' function must be a 'css' function result: "+d+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(i)+n[o+1],n[0]);return new F(t,n,se)},Ce=(n,e)=>{if(Z)n.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let r=document.createElement("style"),i=Q.litNonce;i!==void 0&&r.setAttribute("nonce",i),r.textContent=t.cssText,n.appendChild(r)}},ae=Z?n=>n:n=>n instanceof CSSStyleSheet?(e=>{let t="";for(let r of e.cssRules)t+=r.cssText;return Ee(t)})(n):n;var{is:Qe,defineProperty:Ze,getOwnPropertyDescriptor:et,getOwnPropertyNames:tt,getOwnPropertySymbols:rt,getPrototypeOf:it}=Object,ee=globalThis,Pe=ee.trustedTypes,nt=Pe?Pe.emptyScript:"",st=ee.reactiveElementPolyfillSupport,V=(n,e)=>n,oe={toAttribute(n,e){switch(e){case Boolean:n=n?nt:null;break;case Object:case Array:n=n==null?n:JSON.stringify(n)}return n},fromAttribute(n,e){let t=n;switch(e){case Boolean:t=n!==null;break;case Number:t=n===null?null:Number(n);break;case Object:case Array:try{t=JSON.parse(n)}catch{t=null}}return t}},ke=(n,e)=>!Qe(n,e),Me={attribute:!0,type:String,converter:oe,reflect:!1,useDefault:!1,hasChanged:ke};Symbol.metadata??=Symbol("metadata"),ee.litPropertyMetadata??=new WeakMap;var O=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=Me){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let r=Symbol(),i=this.getPropertyDescriptor(e,r,t);i!==void 0&&Ze(this.prototype,e,i)}}static getPropertyDescriptor(e,t,r){let{get:i,set:o}=et(this.prototype,e)??{get(){return this[t]},set(d){this[t]=d}};return{get:i,set(d){let h=i?.call(this);o?.call(this,d),this.requestUpdate(e,h,r)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??Me}static _$Ei(){if(this.hasOwnProperty(V("elementProperties")))return;let e=it(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(V("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(V("properties"))){let t=this.properties,r=[...tt(t),...rt(t)];for(let i of r)this.createProperty(i,t[i])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[r,i]of t)this.elementProperties.set(r,i)}this._$Eh=new Map;for(let[t,r]of this.elementProperties){let i=this._$Eu(t,r);i!==void 0&&this._$Eh.set(i,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let r=new Set(e.flat(1/0).reverse());for(let i of r)t.unshift(ae(i))}else e!==void 0&&t.push(ae(e));return t}static _$Eu(e,t){let r=t.attribute;return r===!1?void 0:typeof r=="string"?r:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let r of t.keys())this.hasOwnProperty(r)&&(e.set(r,this[r]),delete this[r]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return Ce(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,r){this._$AK(e,r)}_$ET(e,t){let r=this.constructor.elementProperties.get(e),i=this.constructor._$Eu(e,r);if(i!==void 0&&r.reflect===!0){let o=(r.converter?.toAttribute!==void 0?r.converter:oe).toAttribute(t,r.type);this._$Em=e,o==null?this.removeAttribute(i):this.setAttribute(i,o),this._$Em=null}}_$AK(e,t){let r=this.constructor,i=r._$Eh.get(e);if(i!==void 0&&this._$Em!==i){let o=r.getPropertyOptions(i),d=typeof o.converter=="function"?{fromAttribute:o.converter}:o.converter?.fromAttribute!==void 0?o.converter:oe;this._$Em=i;let h=d.fromAttribute(t,o.type);this[i]=h??this._$Ej?.get(i)??h,this._$Em=null}}requestUpdate(e,t,r,i=!1,o){if(e!==void 0){let d=this.constructor;if(i===!1&&(o=this[e]),r??=d.getPropertyOptions(e),!((r.hasChanged??ke)(o,t)||r.useDefault&&r.reflect&&o===this._$Ej?.get(e)&&!this.hasAttribute(d._$Eu(e,r))))return;this.C(e,t,r)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:r,reflect:i,wrapped:o},d){r&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,d??t??this[e]),o!==!0||d!==void 0)||(this._$AL.has(e)||(this.hasUpdated||r||(t=void 0),this._$AL.set(e,t)),i===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[i,o]of this._$Ep)this[i]=o;this._$Ep=void 0}let r=this.constructor.elementProperties;if(r.size>0)for(let[i,o]of r){let{wrapped:d}=o,h=this[i];d!==!0||this._$AL.has(i)||h===void 0||this.C(i,void 0,o,h)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(r=>r.hostUpdate?.()),this.update(t)):this._$EM()}catch(r){throw e=!1,this._$EM(),r}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};O.elementStyles=[],O.shadowRootOptions={mode:"open"},O[V("elementProperties")]=new Map,O[V("finalized")]=new Map,st?.({ReactiveElement:O}),(ee.reactiveElementVersions??=[]).push("2.1.2");var fe=globalThis,qe=n=>n,te=fe.trustedTypes,Te=te?te.createPolicy("lit-html",{createHTML:n=>n}):void 0,Ue="$lit$",L=`lit$${Math.random().toFixed(9).slice(2)}$`,Ie="?"+L,at=`<${Ie}>`,N=document,K=()=>N.createComment(""),J=n=>n===null||typeof n!="object"&&typeof n!="function",me=Array.isArray,ot=n=>me(n)||typeof n?.[Symbol.iterator]=="function",le=`[ 	
\f\r]`,W=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,Oe=/-->/g,Le=/>/g,R=RegExp(`>|${le}(?:([^\\s"'>=/]+)(${le}*=${le}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),Re=/'/g,He=/"/g,Be=/^(?:script|style|textarea|title)$/i,ve=n=>(e,...t)=>({_$litType$:n,strings:e,values:t}),M=ve(1),_t=ve(2),At=ve(3),U=Symbol.for("lit-noChange"),P=Symbol.for("lit-nothing"),Ne=new WeakMap,H=N.createTreeWalker(N,129);function ze(n,e){if(!me(n)||!n.hasOwnProperty("raw"))throw Error("invalid template strings array");return Te!==void 0?Te.createHTML(e):e}var lt=(n,e)=>{let t=n.length-1,r=[],i,o=e===2?"<svg>":e===3?"<math>":"",d=W;for(let h=0;h<t;h++){let m=n[h],_,x,$=-1,f=0;for(;f<m.length&&(d.lastIndex=f,x=d.exec(m),x!==null);)f=d.lastIndex,d===W?x[1]==="!--"?d=Oe:x[1]!==void 0?d=Le:x[2]!==void 0?(Be.test(x[2])&&(i=RegExp("</"+x[2],"g")),d=R):x[3]!==void 0&&(d=R):d===R?x[0]===">"?(d=i??W,$=-1):x[1]===void 0?$=-2:($=d.lastIndex-x[2].length,_=x[1],d=x[3]===void 0?R:x[3]==='"'?He:Re):d===He||d===Re?d=R:d===Oe||d===Le?d=W:(d=R,i=void 0);let A=d===R&&n[h+1].startsWith("/>")?" ":"";o+=d===W?m+at:$>=0?(r.push(_),m.slice(0,$)+Ue+m.slice($)+L+A):m+L+($===-2?h:A)}return[ze(n,o+(n[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),r]},X=class n{constructor({strings:e,_$litType$:t},r){let i;this.parts=[];let o=0,d=0,h=e.length-1,m=this.parts,[_,x]=lt(e,t);if(this.el=n.createElement(_,r),H.currentNode=this.el.content,t===2||t===3){let $=this.el.content.firstChild;$.replaceWith(...$.childNodes)}for(;(i=H.nextNode())!==null&&m.length<h;){if(i.nodeType===1){if(i.hasAttributes())for(let $ of i.getAttributeNames())if($.endsWith(Ue)){let f=x[d++],A=i.getAttribute($).split(L),y=/([.?@])?(.*)/.exec(f);m.push({type:1,index:o,name:y[2],strings:A,ctor:y[1]==="."?ce:y[1]==="?"?ue:y[1]==="@"?he:B}),i.removeAttribute($)}else $.startsWith(L)&&(m.push({type:6,index:o}),i.removeAttribute($));if(Be.test(i.tagName)){let $=i.textContent.split(L),f=$.length-1;if(f>0){i.textContent=te?te.emptyScript:"";for(let A=0;A<f;A++)i.append($[A],K()),H.nextNode(),m.push({type:2,index:++o});i.append($[f],K())}}}else if(i.nodeType===8)if(i.data===Ie)m.push({type:2,index:o});else{let $=-1;for(;($=i.data.indexOf(L,$+1))!==-1;)m.push({type:7,index:o}),$+=L.length-1}o++}}static createElement(e,t){let r=N.createElement("template");return r.innerHTML=e,r}};function I(n,e,t=n,r){if(e===U)return e;let i=r!==void 0?t._$Co?.[r]:t._$Cl,o=J(e)?void 0:e._$litDirective$;return i?.constructor!==o&&(i?._$AO?.(!1),o===void 0?i=void 0:(i=new o(n),i._$AT(n,t,r)),r!==void 0?(t._$Co??=[])[r]=i:t._$Cl=i),i!==void 0&&(e=I(n,i._$AS(n,e.values),i,r)),e}var de=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:r}=this._$AD,i=(e?.creationScope??N).importNode(t,!0);H.currentNode=i;let o=H.nextNode(),d=0,h=0,m=r[0];for(;m!==void 0;){if(d===m.index){let _;m.type===2?_=new G(o,o.nextSibling,this,e):m.type===1?_=new m.ctor(o,m.name,m.strings,this,e):m.type===6&&(_=new pe(o,this,e)),this._$AV.push(_),m=r[++h]}d!==m?.index&&(o=H.nextNode(),d++)}return H.currentNode=N,i}p(e){let t=0;for(let r of this._$AV)r!==void 0&&(r.strings!==void 0?(r._$AI(e,r,t),t+=r.strings.length-2):r._$AI(e[t])),t++}},G=class n{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,r,i){this.type=2,this._$AH=P,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=r,this.options=i,this._$Cv=i?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=I(this,e,t),J(e)?e===P||e==null||e===""?(this._$AH!==P&&this._$AR(),this._$AH=P):e!==this._$AH&&e!==U&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):ot(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==P&&J(this._$AH)?this._$AA.nextSibling.data=e:this.T(N.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:r}=e,i=typeof r=="number"?this._$AC(e):(r.el===void 0&&(r.el=X.createElement(ze(r.h,r.h[0]),this.options)),r);if(this._$AH?._$AD===i)this._$AH.p(t);else{let o=new de(i,this),d=o.u(this.options);o.p(t),this.T(d),this._$AH=o}}_$AC(e){let t=Ne.get(e.strings);return t===void 0&&Ne.set(e.strings,t=new X(e)),t}k(e){me(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,r,i=0;for(let o of e)i===t.length?t.push(r=new n(this.O(K()),this.O(K()),this,this.options)):r=t[i],r._$AI(o),i++;i<t.length&&(this._$AR(r&&r._$AB.nextSibling,i),t.length=i)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let r=qe(e).nextSibling;qe(e).remove(),e=r}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},B=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,r,i,o){this.type=1,this._$AH=P,this._$AN=void 0,this.element=e,this.name=t,this._$AM=i,this.options=o,r.length>2||r[0]!==""||r[1]!==""?(this._$AH=Array(r.length-1).fill(new String),this.strings=r):this._$AH=P}_$AI(e,t=this,r,i){let o=this.strings,d=!1;if(o===void 0)e=I(this,e,t,0),d=!J(e)||e!==this._$AH&&e!==U,d&&(this._$AH=e);else{let h=e,m,_;for(e=o[0],m=0;m<o.length-1;m++)_=I(this,h[r+m],t,m),_===U&&(_=this._$AH[m]),d||=!J(_)||_!==this._$AH[m],_===P?e=P:e!==P&&(e+=(_??"")+o[m+1]),this._$AH[m]=_}d&&!i&&this.j(e)}j(e){e===P?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},ce=class extends B{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===P?void 0:e}},ue=class extends B{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==P)}},he=class extends B{constructor(e,t,r,i,o){super(e,t,r,i,o),this.type=5}_$AI(e,t=this){if((e=I(this,e,t,0)??P)===U)return;let r=this._$AH,i=e===P&&r!==P||e.capture!==r.capture||e.once!==r.once||e.passive!==r.passive,o=e!==P&&(r===P||i);i&&this.element.removeEventListener(this.name,this,r),o&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},pe=class{constructor(e,t,r){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=r}get _$AU(){return this._$AM._$AU}_$AI(e){I(this,e)}};var dt=fe.litHtmlPolyfillSupport;dt?.(X,G),(fe.litHtmlVersions??=[]).push("3.3.2");var De=(n,e,t)=>{let r=t?.renderBefore??e,i=r._$litPart$;if(i===void 0){let o=t?.renderBefore??null;r._$litPart$=i=new G(e.insertBefore(K(),o),o,void 0,t??{})}return i._$AI(n),i};var ge=globalThis,q=class extends O{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=De(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return U}};q._$litElement$=!0,q.finalized=!0,ge.litElementHydrateSupport?.({LitElement:q});var ct=ge.litElementPolyfillSupport;ct?.({LitElement:q});(ge.litElementVersions??=[]).push("4.2.2");ye();function Je(n){var e=!1;function t(){e||(e=!0,setTimeout(function(){e=!1,r()},0))}function r(){var h=document.querySelector("bn-context");if(h){var m=getComputedStyle(h),_=h.clientWidth-parseFloat(m.paddingLeft)-parseFloat(m.paddingRight);_<=0||h.querySelectorAll(":scope > bn-layout-page").forEach(function(x){var $=x.offsetWidth,f=x.offsetHeight;if(!($<=0)){var A=Math.min(1,_/$);x.style.setProperty("--bino-fit-scale",String(A)),x.style.setProperty("--bino-fit-w",$+"px"),x.style.setProperty("--bino-fit-h",f+"px")}})}}var i=new ResizeObserver(t);i.observe(n);var o=new ResizeObserver(t);function d(){o.disconnect(),document.querySelectorAll("bn-context > bn-layout-page").forEach(function(h){o.observe(h)}),t()}return{rebind:d,schedule:t}}var mt="Enter a valid value.",$e=class extends q{static properties={routes:{type:Object},queryParams:{type:Array},missingParams:{type:Array},currentPath:{type:String,attribute:"current-path"},mode:{type:String,reflect:!0},open:{type:Boolean,reflect:!0},_loading:{state:!0},_errors:{state:!0},_serverMissing:{state:!0}};static styles=j`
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
  `;constructor(){super(),this.routes={},this.queryParams=[],this.missingParams=[],this.currentPath="/",this.mode="pinned",this.open=!0,this._loading=!1,this._errors=new Set,this._serverMissing=new Set}focusFirst(){var e=this;this.updateComplete.then(function(){var t=e.renderRoot.querySelector(".route-list a, .param-input, .apply-btn");t&&t.focus()})}willUpdate(e){e.has("open")&&(this.inert=!this.open),e.has("missingParams")&&(this._errors=new Set(this.missingParams),this._serverMissing=new Set(this.missingParams))}updateConfig(e){e.routes!==void 0&&(this.routes=e.routes),e.queryParams!==void 0&&(this.queryParams=e.queryParams),e.missingParams!==void 0&&(this.missingParams=e.missingParams),e.currentPath!==void 0&&(this.currentPath=e.currentPath)}setLoading(e){this._loading=e}render(){var e=Object.keys(this.routes).sort(),t=e.length>0,r=this.queryParams.length>0;this.hidden=!t&&!r;var i=new URLSearchParams(window.location.search);return M`
      ${t?this._renderNavigation(e):""}
      ${r?this._renderParams(i):""}
    `}_renderNavigation(e){return M`
      <div class="sitemap">
        <h3>Navigation</h3>
        <ul class="route-list">
          ${e.map(t=>{var r=this.routes[t]||t,i=t===this.currentPath;return M`
              <li class=${i?"active":""}>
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
    `}_renderParamGroup(e,t){var r=t.get(e.name),i=null;e.type==="number_range"&&(i=t.get(e.name+"_max")),r===null&&e.default!==void 0&&e.default!==null&&(r=e.default),r=r||"",i=i||"";var o=this._errors.has(e.name),d=o&&this._serverMissing.has(e.name),h="param-"+e.name,m=[e.description?h+"-desc":"",e.optionsFailed?h+"-options":"",o?h+"-error":""].filter(Boolean).join(" ");return M`
      <div class="param-group ${d?"missing":""}">
        <label class="param-label" for=${h}>
          ${e.name}${e.required?M`<span class="required" aria-hidden="true">*</span>`:""}
        </label>
        ${e.description?M`<p class="param-desc" id="${h}-desc">${e.description}</p>`:""}
        ${e.optionsFailed?M`<p class="param-desc param-options-failed" id="${h}-options">Options could not be loaded.</p>`:""}
        ${this._buildInput(e,r,i,o,m)}
        <p class="param-desc param-error" id="${h}-error" ?hidden=${!o}>${mt}</p>
      </div>
    `}_buildInput(e,t,r,i,o){var d=e.type||"string",h=e.options||{},m=i?" invalid":"",_="param-"+e.name,x=i?"true":"false",$=o||P,f=e.required?"true":P;switch(d){case"number":return M`<input type="number"
          class="param-input${m}" id=${_}
          name=${e.name} .value=${t}
          data-required=${e.required} data-param=${e.name}
          aria-required=${f} aria-invalid=${x} aria-describedby=${$}
          placeholder=${e.default!=null?String(e.default):""}
          min=${h.min??""} max=${h.max??""} step=${h.step??""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;case"number_range":{var A=h.min!==void 0?h.min:0,y=h.max!==void 0?h.max:100,E=h.step!==void 0?h.step:1,w=t!==""?parseFloat(t):A,b=r!==""?parseFloat(r):y;return M`
          <div class="range-slider-container">
            <div class="range-values">
              <span class="range-value" id="range-min-${e.name}">${w}</span>
              <span class="range-sep">\u2013</span>
              <span class="range-value" id="range-max-${e.name}">${b}</span>
            </div>
            <div class="dual-range">
              <input type="range" class="param-input range-slider range-min${m}"
                id=${_} aria-label="${e.name} minimum"
                name=${e.name} .value=${String(w)}
                min=${A} max=${y} step=${E}
                data-required=${e.required} data-param=${e.name}
                aria-invalid=${x} aria-describedby=${$}
                @input=${this._onRangeInput}>
              <input type="range" class="param-input range-slider range-max"
                id="${_}-max" aria-label="${e.name} maximum"
                name="${e.name}_max" .value=${String(b)}
                min=${A} max=${y} step=${E}
                data-required="false" data-param=${e.name}
                aria-describedby=${$}
                @input=${this._onRangeInput}>
            </div>
          </div>`}case"select":return M`
          <select class="param-input param-select${m}" id=${_}
            name=${e.name} data-required=${e.required} data-param=${e.name}
            aria-required=${f} aria-invalid=${x} aria-describedby=${$}
            @keypress=${this._onKeypress} @input=${this._onInputChange}>
            ${e.required?"":M`<option value="">-- Select --</option>`}
            ${(h.items||[]).map(l=>M`
              <option value=${l.value} ?selected=${t===l.value}>
                ${l.label||l.value}
              </option>
            `)}
          </select>`;case"date":return M`<input type="date" class="param-input${m}" id=${_}
          name=${e.name} .value=${t}
          data-required=${e.required} data-param=${e.name}
          aria-required=${f} aria-invalid=${x} aria-describedby=${$}
          placeholder=${e.default!=null?String(e.default):""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;case"date_time":return M`<input type="datetime-local" class="param-input${m}" id=${_}
          name=${e.name} .value=${t}
          data-required=${e.required} data-param=${e.name}
          aria-required=${f} aria-invalid=${x} aria-describedby=${$}
          placeholder=${e.default!=null?String(e.default):""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;default:return M`<input type="text" class="param-input${m}" id=${_}
          name=${e.name} .value=${t}
          data-required=${e.required} data-param=${e.name}
          aria-required=${f} aria-invalid=${x} aria-describedby=${$}
          placeholder=${e.default!=null?String(e.default):""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`}}updated(){this._setupRangeSliders()}_setupRangeSliders(){var e=this;this.renderRoot.querySelectorAll(".dual-range").forEach(function(t){var r=t.querySelector(".range-min"),i=t.querySelector(".range-max");if(!r||!i||r._rangeSetup)return;r._rangeSetup=!0;var o=e.renderRoot.getElementById("range-min-"+r.name),d=e.renderRoot.getElementById("range-max-"+i.name);function h(){var m=parseFloat(r.value),_=parseFloat(i.value);m>_&&(this===r?(r.value=_,m=_):(i.value=m,_=m)),o&&(o.textContent=r.value),d&&(d.textContent=i.value)}r.addEventListener("input",h),i.addEventListener("input",h)})}_onRouteClick(e,t){e.preventDefault(),this.dispatchEvent(new CustomEvent("bino-navigate",{detail:{path:t},bubbles:!0,composed:!0}))}_onKeypress(e){e.key==="Enter"&&this._onApply()}_onInputChange(e){var t=e.target.dataset.param;if(this._serverMissing.has(t)){var r=new Set(this._serverMissing);r.delete(t),this._serverMissing=r}if(this._errors.has(t)){var i=new Set(this._errors);i.delete(t),this._errors=i}}_onRangeInput(e){this._onInputChange(e)}_onApply(){var e=this.renderRoot.querySelectorAll(".param-input"),t=new URLSearchParams,r=!0,i=new Set;e.forEach(function(o){var d=o.name,h=o.value.trim(),m=o.dataset.required==="true";m&&!h?(i.add(o.dataset.param),r=!1):h&&t.set(d,h)}),this._errors=i,r&&this.dispatchEvent(new CustomEvent("bino-apply-params",{detail:{params:t},bubbles:!0,composed:!0}))}};customElements.define("bino-control-panel",$e);var D=window.__binoServeConfig||{},ne=D.routes||{},ie=D.queryParams||[],z=D.missingParams||[],Y=D.currentPath||"/",Xe=D.currentURL||"/",_e=D.initialContextBase64||"",Ae=class extends q{static properties={narrow:{type:Boolean,reflect:!0},sidebarOpen:{type:Boolean,reflect:!0,attribute:"sidebar-open"},chromeless:{type:Boolean,reflect:!0}};static styles=j`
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
    `}firstUpdated(){this._controlPanel=this.renderRoot.querySelector("bino-control-panel"),this._outlet=this.renderRoot.getElementById("outlet"),this._fit=Je(this._outlet),this._controlPanel&&this._controlPanel.updateConfig({routes:ne,queryParams:ie,missingParams:z,currentPath:Y}),this._syncChrome(),this._mq=window.matchMedia("(min-width: 1024px)"),this._mq.addEventListener("change",this._syncMode.bind(this)),this._syncMode(),document.addEventListener("keydown",this._onKeydown.bind(this)),this.addEventListener("bino-apply-params",this._onApplyParams.bind(this)),this.addEventListener("bino-navigate",this._onNavigate.bind(this)),this._initContent()}_syncMode(){var e=this._mq.matches;this.narrow=!e,this.sidebarOpen=e,this._controlPanel&&(this._controlPanel.mode=e?"pinned":"drawer",this._controlPanel.open=this.sidebarOpen)}_syncChrome(){this.chromeless=Object.keys(ne).length===0&&ie.length===0}_toggleSidebar(){this.sidebarOpen=!this.sidebarOpen,this._controlPanel&&(this._controlPanel.open=this.sidebarOpen,this.narrow&&this.sidebarOpen&&this._controlPanel.focusFirst())}_closeSidebar(){if(this.sidebarOpen){this.sidebarOpen=!1,this._controlPanel&&(this._controlPanel.open=!1);var e=this.renderRoot.getElementById("sidebar-toggle");e&&e.focus()}}_onKeydown(e){e.key==="Escape"&&this.narrow&&this.sidebarOpen&&this._closeSidebar()}_initContent(){if(z&&z.length>0){document.readyState==="loading"?document.addEventListener("DOMContentLoaded",this._showMissingParamsMessage.bind(this)):this._showMissingParamsMessage();return}var e=this;Promise.resolve().then(()=>(ye(),Ke)).then(function(t){t.waitForEngine().then(function(){e._injectInitialContent()})})}_injectInitialContent(){if(_e){var e=re(_e),t=new DOMParser;be(e,t),_e=null,this._fit.rebind()}}_showMissingParamsMessage(){var e=document.querySelector("bn-context");e&&e.remove();var t=this.querySelector(".bino-missing-params-banner");t&&t.remove();var r=document.createElement("div");r.className="bino-missing-params-banner",r.innerHTML='<div class="bino-missing-icon">\u26A0</div><div class="bino-missing-text"><strong>Required parameters missing</strong><p>Please fill in the required fields marked with <span class="required">*</span> to view the report.</p></div>',this.appendChild(r)}_onApplyParams(e){this.narrow&&this._closeSidebar();var t=e.detail.params,r=Y,i=t.toString();i&&(r+="?"+i),this._navigateTo(r)}_onNavigate(e){this.narrow&&this._closeSidebar();var t=e.detail.path;this._navigateTo(t)}_navigateTo(e){this._loadContent(e,!0)}_loadContent(e,t){var r=this,i=this._loadSeq=(this._loadSeq||0)+1;t||(this._urlAhead=!0);var o=document.querySelector("bn-context");o&&(o.style.opacity="0.5"),this._controlPanel&&this._controlPanel.setLoading(!0);var d=new DOMParser;fetch(e,{headers:{"X-Requested-With":"bino-serve"}}).then(function(h){if(!h.ok)throw new Error("HTTP "+h.status);return h.text()}).then(function(h){if(i===r._loadSeq){var m=d.parseFromString(h,"text/html"),_=m.getElementById("bino-serve-config");if(!_)throw new Error("no config script in response");var x=_.textContent,$=x.match(/window\.__binoServeConfig\s*=\s*(\{[\s\S]*\})\s*;?\s*$/),f={};if($&&$[1])try{f=JSON.parse($[1])}catch(u){console.error("bino: failed to parse config",u)}var A=f.missingParams||[],y=f.queryParams||[],E=f.currentPath||Y,w=f.initialContextBase64||"";z=A,ie=y,Y=E;var b=document.querySelector("bn-context");if(w){var l=re(w),p=d.parseFromString(l,"text/html"),s=p.querySelector("bn-context");if(s){if(b)b.replaceWith(s);else{var a=r.querySelector(".bino-missing-params-banner");a&&a.remove(),r.appendChild(s)}r._fit.rebind(),r._outlet.scrollTop=0}}else z.length>0&&(b&&b.remove(),r._showMissingParamsMessage(),r._outlet.scrollTop=0);var c=m.querySelector("title");c&&(document.title=c.textContent),r._controlPanel&&(r._controlPanel.updateConfig({routes:ne,queryParams:ie,missingParams:z,currentPath:Y}),r._controlPanel.setLoading(!1)),r._syncChrome(),t&&history.pushState({url:e},"",e),r._urlAhead=!1}}).catch(function(h){if(i===r._loadSeq){if(console.error("bino: navigation failed",h),r._controlPanel&&r._controlPanel.setLoading(!1),t&&!r._urlAhead){o&&(o.style.opacity="1"),alert("Failed to load: "+h.message);return}r._showLoadError(h.message),r._urlAhead=!1}})}_showLoadError(e){var t=document.querySelector("bn-context");t&&t.remove();var r=this.querySelector(".bino-missing-params-banner");r&&r.remove();var i=document.createElement("div");i.className="bino-missing-params-banner",i.innerHTML='<div class="bino-missing-icon">\u26A0</div><div class="bino-missing-text"><strong>Failed to load this page</strong><p></p></div>',i.querySelector("p").textContent=e,this.appendChild(i),this._outlet.scrollTop=0}};customElements.define("bino-serve-shell",Ae);document.addEventListener("click",function(n){var e=n.target.closest("a[href]");if(e){var t=e.getAttribute("href");if(!(!t||t.startsWith("http")||t.startsWith("//")||t.startsWith("#"))){var r=new URL(t,window.location.origin),i=r.pathname;if(ne.hasOwnProperty(i)){n.preventDefault();var o=document.querySelector("bino-serve-shell");o&&o._navigateTo(i+r.search)}}}});window.addEventListener("popstate",function(n){if(n.state&&n.state.url){var e=document.querySelector("bino-serve-shell");e&&e._loadContent(n.state.url,!1)}});history.state||history.replaceState({url:Xe},"",Xe);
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
*/
