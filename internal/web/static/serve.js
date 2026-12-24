var st=Object.defineProperty;var Me=(i,e,t)=>()=>{if(t)throw t[0];try{return i&&(e=i(i=0)),e}catch(r){throw t=[r],r}};var at=(i,e)=>{for(var t in e)st(i,t,{get:e[t],enumerable:!0})};var Ge,Je=Me(()=>{Ge=(function(){"use strict";let i=()=>{},e={morphStyle:"outerHTML",callbacks:{beforeNodeAdded:i,afterNodeAdded:i,beforeNodeMorphed:i,afterNodeMorphed:i,beforeNodeRemoved:i,afterNodeRemoved:i,beforeAttributeUpdated:i},head:{style:"merge",shouldPreserve:f=>f.getAttribute("im-preserve")==="true",shouldReAppend:f=>f.getAttribute("im-re-append")==="true",shouldRemove:i,afterHeadMorphed:i},restoreFocus:!0};function t(f,y,_={}){f=x(f);let E=$(y),w=S(f,E,_),g=n(w,()=>h(w,f,E,l=>l.morphStyle==="innerHTML"?(o(l,f,E),Array.from(f.childNodes)):r(l,f,E)));return w.pantry.remove(),g}function r(f,y,_){let E=$(y);return o(f,E,_,y,y.nextSibling),Array.from(E.childNodes)}function n(f,y){if(!f.config.restoreFocus)return y();let _=document.activeElement;if(!(_ instanceof HTMLInputElement||_ instanceof HTMLTextAreaElement))return y();let{id:E,selectionStart:w,selectionEnd:g}=_,l=y();return E&&E!==document.activeElement?.getAttribute("id")&&(_=f.target.querySelector(`[id="${E}"]`),_?.focus()),_&&!_.selectionEnd&&g&&_.setSelectionRange(w,g),l}let o=(function(){function f(s,a,c,d=null,v=null){a instanceof HTMLTemplateElement&&c instanceof HTMLTemplateElement&&(a=a.content,c=c.content),d||=a.firstChild;for(let b of c.childNodes){if(d&&d!=v){let P=_(s,b,d,v);if(P){P!==d&&w(s,d,P),u(P,b,s),d=P.nextSibling;continue}}if(b instanceof Element){let P=b.getAttribute("id");if(s.persistentIds.has(P)){let O=g(a,P,d,s);u(O,b,s),d=O.nextSibling;continue}}let A=y(a,b,d,s);A&&(d=A.nextSibling)}for(;d&&d!=v;){let b=d;d=d.nextSibling,E(s,b)}}function y(s,a,c,d){if(d.callbacks.beforeNodeAdded(a)===!1)return null;if(d.idMap.has(a)){let v=document.createElement(a.tagName);return s.insertBefore(v,c),u(v,a,d),d.callbacks.afterNodeAdded(v),v}else{let v=document.importNode(a,!0);return s.insertBefore(v,c),d.callbacks.afterNodeAdded(v),v}}let _=(function(){function s(d,v,b,A){let P=null,O=v.nextSibling,Ce=0,q=b;for(;q&&q!=A;){if(c(q,v)){if(a(d,q,v))return q;P===null&&(d.idMap.has(q)||(P=q))}if(P===null&&O&&c(q,O)&&(Ce++,O=O.nextSibling,Ce>=2&&(P=void 0)),d.activeElementAndParents.includes(q))break;q=q.nextSibling}return P||null}function a(d,v,b){let A=d.idMap.get(v),P=d.idMap.get(b);if(!P||!A)return!1;for(let O of A)if(P.has(O))return!0;return!1}function c(d,v){let b=d,A=v;return b.nodeType===A.nodeType&&b.tagName===A.tagName&&(!b.getAttribute?.("id")||b.getAttribute?.("id")===A.getAttribute?.("id"))}return s})();function E(s,a){if(s.idMap.has(a))p(s.pantry,a,null);else{if(s.callbacks.beforeNodeRemoved(a)===!1)return;a.parentNode?.removeChild(a),s.callbacks.afterNodeRemoved(a)}}function w(s,a,c){let d=a;for(;d&&d!==c;){let v=d;d=d.nextSibling,E(s,v)}return d}function g(s,a,c,d){let v=d.target.getAttribute?.("id")===a&&d.target||d.target.querySelector(`[id="${a}"]`)||d.pantry.querySelector(`[id="${a}"]`);return l(v,d),p(s,v,c),v}function l(s,a){let c=s.getAttribute("id");for(;s=s.parentNode;){let d=a.idMap.get(s);d&&(d.delete(c),d.size||a.idMap.delete(s))}}function p(s,a,c){if(s.moveBefore)try{s.moveBefore(a,c)}catch{s.insertBefore(a,c)}else s.insertBefore(a,c)}return f})(),u=(function(){function f(l,p,s){return s.ignoreActive&&l===document.activeElement?null:(s.callbacks.beforeNodeMorphed(l,p)===!1||(l instanceof HTMLHeadElement&&s.head.ignore||(l instanceof HTMLHeadElement&&s.head.style!=="morph"?m(l,p,s):(y(l,p,s),g(l,s)||o(s,l,p))),s.callbacks.afterNodeMorphed(l,p)),l)}function y(l,p,s){let a=p.nodeType;if(a===1){let c=l,d=p,v=c.attributes,b=d.attributes;for(let A of b)w(A.name,c,"update",s)||c.getAttribute(A.name)!==A.value&&c.setAttribute(A.name,A.value);for(let A=v.length-1;0<=A;A--){let P=v[A];if(P&&!d.hasAttribute(P.name)){if(w(P.name,c,"remove",s))continue;c.removeAttribute(P.name)}}g(c,s)||_(c,d,s)}(a===8||a===3)&&l.nodeValue!==p.nodeValue&&(l.nodeValue=p.nodeValue)}function _(l,p,s){if(l instanceof HTMLInputElement&&p instanceof HTMLInputElement&&p.type!=="file"){let a=p.value,c=l.value;E(l,p,"checked",s),E(l,p,"disabled",s),p.hasAttribute("value")?c!==a&&(w("value",l,"update",s)||(l.setAttribute("value",a),l.value=a)):w("value",l,"remove",s)||(l.value="",l.removeAttribute("value"))}else if(l instanceof HTMLOptionElement&&p instanceof HTMLOptionElement)E(l,p,"selected",s);else if(l instanceof HTMLTextAreaElement&&p instanceof HTMLTextAreaElement){let a=p.value,c=l.value;if(w("value",l,"update",s))return;a!==c&&(l.value=a),l.firstChild&&l.firstChild.nodeValue!==a&&(l.firstChild.nodeValue=a)}}function E(l,p,s,a){let c=p[s],d=l[s];if(c!==d){let v=w(s,l,"update",a);v||(l[s]=p[s]),c?v||l.setAttribute(s,""):w(s,l,"remove",a)||l.removeAttribute(s)}}function w(l,p,s,a){return l==="value"&&a.ignoreActiveValue&&p===document.activeElement?!0:a.callbacks.beforeAttributeUpdated(l,p,s)===!1}function g(l,p){return!!p.ignoreActiveValue&&l===document.activeElement&&l!==document.body}return f})();function h(f,y,_,E){if(f.head.block){let w=y.querySelector("head"),g=_.querySelector("head");if(w&&g){let l=m(w,g,f);return Promise.all(l).then(()=>{let p=Object.assign(f,{head:{block:!1,ignore:!0}});return E(p)})}}return E(f)}function m(f,y,_){let E=[],w=[],g=[],l=[],p=new Map;for(let a of y.children)p.set(a.outerHTML,a);for(let a of f.children){let c=p.has(a.outerHTML),d=_.head.shouldReAppend(a),v=_.head.shouldPreserve(a);c||v?d?w.push(a):(p.delete(a.outerHTML),g.push(a)):_.head.style==="append"?d&&(w.push(a),l.push(a)):_.head.shouldRemove(a)!==!1&&w.push(a)}l.push(...p.values());let s=[];for(let a of l){let c=document.createRange().createContextualFragment(a.outerHTML).firstChild;if(_.callbacks.beforeNodeAdded(c)!==!1){if("href"in c&&c.href||"src"in c&&c.src){let d,v=new Promise(function(b){d=b});c.addEventListener("load",function(){d()}),s.push(v)}f.appendChild(c),_.callbacks.afterNodeAdded(c),E.push(c)}}for(let a of w)_.callbacks.beforeNodeRemoved(a)!==!1&&(f.removeChild(a),_.callbacks.afterNodeRemoved(a));return _.head.afterHeadMorphed(f,{added:E,kept:g,removed:w}),s}let S=(function(){function f(s,a,c){let{persistentIds:d,idMap:v}=l(s,a),b=y(c),A=b.morphStyle||"outerHTML";if(!["innerHTML","outerHTML"].includes(A))throw`Do not understand how to morph style ${A}`;return{target:s,newContent:a,config:b,morphStyle:A,ignoreActive:b.ignoreActive,ignoreActiveValue:b.ignoreActiveValue,restoreFocus:b.restoreFocus,idMap:v,persistentIds:d,pantry:_(),activeElementAndParents:E(s),callbacks:b.callbacks,head:b.head}}function y(s){let a=Object.assign({},e);return Object.assign(a,s),a.callbacks=Object.assign({},e.callbacks,s.callbacks),a.head=Object.assign({},e.head,s.head),a}function _(){let s=document.createElement("div");return s.hidden=!0,document.body.insertAdjacentElement("afterend",s),s}function E(s){let a=[],c=document.activeElement;if(c?.tagName!=="BODY"&&s.contains(c))for(;c&&(a.push(c),c!==s);)c=c.parentElement;return a}function w(s){let a=Array.from(s.querySelectorAll("[id]"));return s.getAttribute?.("id")&&a.push(s),a}function g(s,a,c,d){for(let v of d){let b=v.getAttribute("id");if(a.has(b)){let A=v;for(;A;){let P=s.get(A);if(P==null&&(P=new Set,s.set(A,P)),P.add(b),A===c)break;A=A.parentElement}}}}function l(s,a){let c=w(s),d=w(a),v=p(c,d),b=new Map;g(b,v,s,c);let A=a.__idiomorphRoot||a;return g(b,v,A,d),{persistentIds:v,idMap:b}}function p(s,a){let c=new Set,d=new Map;for(let{id:b,tagName:A}of s)d.has(b)?c.add(b):d.set(b,A);let v=new Set;for(let{id:b,tagName:A}of a)v.has(b)?c.add(b):d.get(b)===A&&v.add(b);for(let b of c)v.delete(b);return v}return f})(),{normalizeElement:x,normalizeParent:$}=(function(){let f=new WeakSet;function y(g){return g instanceof Document?g.documentElement:g}function _(g){if(g==null)return document.createElement("div");if(typeof g=="string")return _(w(g));if(f.has(g))return g;if(g instanceof Node){if(g.parentNode)return new E(g);{let l=document.createElement("div");return l.append(g),l}}else{let l=document.createElement("div");for(let p of[...g])l.append(p);return l}}class E{constructor(l){this.originalNode=l,this.realParentNode=l.parentNode,this.previousSibling=l.previousSibling,this.nextSibling=l.nextSibling}get childNodes(){let l=[],p=this.previousSibling?this.previousSibling.nextSibling:this.realParentNode.firstChild;for(;p&&p!=this.nextSibling;)l.push(p),p=p.nextSibling;return l}querySelectorAll(l){return this.childNodes.reduce((p,s)=>{if(s instanceof Element){s.matches(l)&&p.push(s);let a=s.querySelectorAll(l);for(let c=0;c<a.length;c++)p.push(a[c])}return p},[])}insertBefore(l,p){return this.realParentNode.insertBefore(l,p)}moveBefore(l,p){return this.realParentNode.moveBefore(l,p)}get __idiomorphRoot(){return this.originalNode}}function w(g){let l=new DOMParser,p=g.replace(/<svg(\s[^>]*>|>)([\s\S]*?)<\/svg>/gim,"");if(p.match(/<\/html>/)||p.match(/<\/head>/)||p.match(/<\/body>/)){let s=l.parseFromString(g,"text/html");if(p.match(/<\/html>/))return f.add(s),s;{let a=s.firstChild;return a&&f.add(a),a}}else{let a=l.parseFromString("<body><template>"+g+"</template></body>","text/html").body.querySelector("template").content;return f.add(a),a}}return{normalizeElement:y,normalizeParent:_}})();return{morph:t,defaults:e}})()});var Ze={};at(Ze,{appBase:()=>Qe,decodeBase64:()=>de,escapeHtml:()=>bt,normalizePath:()=>Xe,swapContext:()=>Se,viewPath:()=>$t,waitForEngine:()=>yt});function de(i){if(!i)return"";try{return new TextDecoder("utf-8").decode(Uint8Array.from(atob(i),function(e){return e.charCodeAt(0)}))}catch(e){return console.error("bino: decode failed",e),""}}function bt(i){var e=document.createElement("div");return e.textContent=i,e.innerHTML}function Xe(i){return i?i.charAt(0)==="/"?i:"/"+i:"/"}function Qe(){var i=document.querySelector("base");if(!i||!i.href)return"";var e=new URL(i.href,window.location.href).pathname;return e==="/"?"":e.replace(/\/+$/,"")}function $t(){var i=Qe(),e=window.location.pathname||"/";return i&&(e===i||e.indexOf(i+"/")===0)&&(e=e.slice(i.length)),Xe(e)}function yt(){return customElements.get("bn-context")?Promise.resolve():customElements.whenDefined("bn-context")}function Se(i,e){if(!i)return console.debug("bino: swapContext skipped - empty html"),!1;e||(e=new DOMParser);var t=e.parseFromString(i,"text/html"),r=t.querySelector("bn-context"),n=document.querySelector("bn-context");return r?n?(_t(n,r),Ge.morph(n,r.innerHTML,{morphStyle:"innerHTML",callbacks:{beforeAttributeUpdated:function(o,u,h){if(o==="class"&&u.tagName&&u.tagName.includes("-"))return!1}}}),!0):(console.debug("bino: swapContext skipped - live DOM has no <bn-context>"),!1):(console.debug("bino: swapContext skipped - incoming HTML has no <bn-context>"),!1)}function _t(i,e){for(var t=0;t<e.attributes.length;t++){var r=e.attributes[t];r.name!=="class"&&i.getAttribute(r.name)!==r.value&&i.setAttribute(r.name,r.value)}for(var n=i.attributes.length-1;n>=0;n--){var o=i.attributes[n].name;o!=="class"&&(e.hasAttribute(o)||i.removeAttribute(o))}}var we=Me(()=>{Je()});var ee=globalThis,te=ee.ShadowRoot&&(ee.ShadyCSS===void 0||ee.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,pe=Symbol(),Te=new WeakMap,W=class{constructor(e,t,r){if(this._$cssResult$=!0,r!==pe)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(te&&e===void 0){let r=t!==void 0&&t.length===1;r&&(e=Te.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),r&&Te.set(t,e))}return e}toString(){return this.cssText}},ke=i=>new W(typeof i=="string"?i:i+"",void 0,pe),K=(i,...e)=>{let t=i.length===1?i[0]:e.reduce((r,n,o)=>r+(u=>{if(u._$cssResult$===!0)return u.cssText;if(typeof u=="number")return u;throw Error("Value passed to 'css' function must be a 'css' function result: "+u+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(n)+i[o+1],i[0]);return new W(t,i,pe)},qe=(i,e)=>{if(te)i.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let r=document.createElement("style"),n=ee.litNonce;n!==void 0&&r.setAttribute("nonce",n),r.textContent=t.cssText,i.appendChild(r)}},fe=te?i=>i:i=>i instanceof CSSStyleSheet?(e=>{let t="";for(let r of e.cssRules)t+=r.cssText;return ke(t)})(i):i;var{is:ot,defineProperty:lt,getOwnPropertyDescriptor:dt,getOwnPropertyNames:ct,getOwnPropertySymbols:ut,getPrototypeOf:ht}=Object,re=globalThis,Re=re.trustedTypes,pt=Re?Re.emptyScript:"",ft=re.reactiveElementPolyfillSupport,Y=(i,e)=>i,me={toAttribute(i,e){switch(e){case Boolean:i=i?pt:null;break;case Object:case Array:i=i==null?i:JSON.stringify(i)}return i},fromAttribute(i,e){let t=i;switch(e){case Boolean:t=i!==null;break;case Number:t=i===null?null:Number(i);break;case Object:case Array:try{t=JSON.parse(i)}catch{t=null}}return t}},Le=(i,e)=>!ot(i,e),Oe={attribute:!0,type:String,converter:me,reflect:!1,useDefault:!1,hasChanged:Le};Symbol.metadata??=Symbol("metadata"),re.litPropertyMetadata??=new WeakMap;var L=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=Oe){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let r=Symbol(),n=this.getPropertyDescriptor(e,r,t);n!==void 0&&lt(this.prototype,e,n)}}static getPropertyDescriptor(e,t,r){let{get:n,set:o}=dt(this.prototype,e)??{get(){return this[t]},set(u){this[t]=u}};return{get:n,set(u){let h=n?.call(this);o?.call(this,u),this.requestUpdate(e,h,r)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??Oe}static _$Ei(){if(this.hasOwnProperty(Y("elementProperties")))return;let e=ht(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(Y("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(Y("properties"))){let t=this.properties,r=[...ct(t),...ut(t)];for(let n of r)this.createProperty(n,t[n])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[r,n]of t)this.elementProperties.set(r,n)}this._$Eh=new Map;for(let[t,r]of this.elementProperties){let n=this._$Eu(t,r);n!==void 0&&this._$Eh.set(n,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let r=new Set(e.flat(1/0).reverse());for(let n of r)t.unshift(fe(n))}else e!==void 0&&t.push(fe(e));return t}static _$Eu(e,t){let r=t.attribute;return r===!1?void 0:typeof r=="string"?r:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let r of t.keys())this.hasOwnProperty(r)&&(e.set(r,this[r]),delete this[r]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return qe(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,r){this._$AK(e,r)}_$ET(e,t){let r=this.constructor.elementProperties.get(e),n=this.constructor._$Eu(e,r);if(n!==void 0&&r.reflect===!0){let o=(r.converter?.toAttribute!==void 0?r.converter:me).toAttribute(t,r.type);this._$Em=e,o==null?this.removeAttribute(n):this.setAttribute(n,o),this._$Em=null}}_$AK(e,t){let r=this.constructor,n=r._$Eh.get(e);if(n!==void 0&&this._$Em!==n){let o=r.getPropertyOptions(n),u=typeof o.converter=="function"?{fromAttribute:o.converter}:o.converter?.fromAttribute!==void 0?o.converter:me;this._$Em=n;let h=u.fromAttribute(t,o.type);this[n]=h??this._$Ej?.get(n)??h,this._$Em=null}}requestUpdate(e,t,r,n=!1,o){if(e!==void 0){let u=this.constructor;if(n===!1&&(o=this[e]),r??=u.getPropertyOptions(e),!((r.hasChanged??Le)(o,t)||r.useDefault&&r.reflect&&o===this._$Ej?.get(e)&&!this.hasAttribute(u._$Eu(e,r))))return;this.C(e,t,r)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:r,reflect:n,wrapped:o},u){r&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,u??t??this[e]),o!==!0||u!==void 0)||(this._$AL.has(e)||(this.hasUpdated||r||(t=void 0),this._$AL.set(e,t)),n===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[n,o]of this._$Ep)this[n]=o;this._$Ep=void 0}let r=this.constructor.elementProperties;if(r.size>0)for(let[n,o]of r){let{wrapped:u}=o,h=this[n];u!==!0||this._$AL.has(n)||h===void 0||this.C(n,void 0,o,h)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(r=>r.hostUpdate?.()),this.update(t)):this._$EM()}catch(r){throw e=!1,this._$EM(),r}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};L.elementStyles=[],L.shadowRootOptions={mode:"open"},L[Y("elementProperties")]=new Map,L[Y("finalized")]=new Map,ft?.({ReactiveElement:L}),(re.reactiveElementVersions??=[]).push("2.1.2");var ge=globalThis,He=i=>i,ie=ge.trustedTypes,Ne=ie?ie.createPolicy("lit-html",{createHTML:i=>i}):void 0,be="$lit$",H=`lit$${Math.random().toFixed(9).slice(2)}$`,$e="?"+H,mt=`<${$e}>`,B=document,J=()=>B.createComment(""),X=i=>i===null||typeof i!="object"&&typeof i!="function",ye=Array.isArray,Fe=i=>ye(i)||typeof i?.[Symbol.iterator]=="function",ve=`[ 	
\f\r]`,G=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,Ue=/-->/g,Be=/>/g,N=RegExp(`>|${ve}(?:([^\\s"'>=/]+)(${ve}*=${ve}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),Ie=/'/g,ze=/"/g,je=/^(?:script|style|textarea|title)$/i,_e=i=>(e,...t)=>({_$litType$:i,strings:e,values:t}),M=_e(1),Mt=_e(2),Tt=_e(3),T=Symbol.for("lit-noChange"),C=Symbol.for("lit-nothing"),De=new WeakMap,U=B.createTreeWalker(B,129);function Ve(i,e){if(!ye(i)||!i.hasOwnProperty("raw"))throw Error("invalid template strings array");return Ne!==void 0?Ne.createHTML(e):e}var We=(i,e)=>{let t=i.length-1,r=[],n,o=e===2?"<svg>":e===3?"<math>":"",u=G;for(let h=0;h<t;h++){let m=i[h],S,x,$=-1,f=0;for(;f<m.length&&(u.lastIndex=f,x=u.exec(m),x!==null);)f=u.lastIndex,u===G?x[1]==="!--"?u=Ue:x[1]!==void 0?u=Be:x[2]!==void 0?(je.test(x[2])&&(n=RegExp("</"+x[2],"g")),u=N):x[3]!==void 0&&(u=N):u===N?x[0]===">"?(u=n??G,$=-1):x[1]===void 0?$=-2:($=u.lastIndex-x[2].length,S=x[1],u=x[3]===void 0?N:x[3]==='"'?ze:Ie):u===ze||u===Ie?u=N:u===Ue||u===Be?u=G:(u=N,n=void 0);let y=u===N&&i[h+1].startsWith("/>")?" ":"";o+=u===G?m+mt:$>=0?(r.push(S),m.slice(0,$)+be+m.slice($)+H+y):m+H+($===-2?h:y)}return[Ve(i,o+(i[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),r]},Q=class i{constructor({strings:e,_$litType$:t},r){let n;this.parts=[];let o=0,u=0,h=e.length-1,m=this.parts,[S,x]=We(e,t);if(this.el=i.createElement(S,r),U.currentNode=this.el.content,t===2||t===3){let $=this.el.content.firstChild;$.replaceWith(...$.childNodes)}for(;(n=U.nextNode())!==null&&m.length<h;){if(n.nodeType===1){if(n.hasAttributes())for(let $ of n.getAttributeNames())if($.endsWith(be)){let f=x[u++],y=n.getAttribute($).split(H),_=/([.?@])?(.*)/.exec(f);m.push({type:1,index:o,name:_[2],strings:y,ctor:_[1]==="."?se:_[1]==="?"?ae:_[1]==="@"?oe:z}),n.removeAttribute($)}else $.startsWith(H)&&(m.push({type:6,index:o}),n.removeAttribute($));if(je.test(n.tagName)){let $=n.textContent.split(H),f=$.length-1;if(f>0){n.textContent=ie?ie.emptyScript:"";for(let y=0;y<f;y++)n.append($[y],J()),U.nextNode(),m.push({type:2,index:++o});n.append($[f],J())}}}else if(n.nodeType===8)if(n.data===$e)m.push({type:2,index:o});else{let $=-1;for(;($=n.data.indexOf(H,$+1))!==-1;)m.push({type:7,index:o}),$+=H.length-1}o++}}static createElement(e,t){let r=B.createElement("template");return r.innerHTML=e,r}};function I(i,e,t=i,r){if(e===T)return e;let n=r!==void 0?t._$Co?.[r]:t._$Cl,o=X(e)?void 0:e._$litDirective$;return n?.constructor!==o&&(n?._$AO?.(!1),o===void 0?n=void 0:(n=new o(i),n._$AT(i,t,r)),r!==void 0?(t._$Co??=[])[r]=n:t._$Cl=n),n!==void 0&&(e=I(i,n._$AS(i,e.values),n,r)),e}var ne=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:r}=this._$AD,n=(e?.creationScope??B).importNode(t,!0);U.currentNode=n;let o=U.nextNode(),u=0,h=0,m=r[0];for(;m!==void 0;){if(u===m.index){let S;m.type===2?S=new j(o,o.nextSibling,this,e):m.type===1?S=new m.ctor(o,m.name,m.strings,this,e):m.type===6&&(S=new le(o,this,e)),this._$AV.push(S),m=r[++h]}u!==m?.index&&(o=U.nextNode(),u++)}return U.currentNode=B,n}p(e){let t=0;for(let r of this._$AV)r!==void 0&&(r.strings!==void 0?(r._$AI(e,r,t),t+=r.strings.length-2):r._$AI(e[t])),t++}},j=class i{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,r,n){this.type=2,this._$AH=C,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=r,this.options=n,this._$Cv=n?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=I(this,e,t),X(e)?e===C||e==null||e===""?(this._$AH!==C&&this._$AR(),this._$AH=C):e!==this._$AH&&e!==T&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):Fe(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==C&&X(this._$AH)?this._$AA.nextSibling.data=e:this.T(B.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:r}=e,n=typeof r=="number"?this._$AC(e):(r.el===void 0&&(r.el=Q.createElement(Ve(r.h,r.h[0]),this.options)),r);if(this._$AH?._$AD===n)this._$AH.p(t);else{let o=new ne(n,this),u=o.u(this.options);o.p(t),this.T(u),this._$AH=o}}_$AC(e){let t=De.get(e.strings);return t===void 0&&De.set(e.strings,t=new Q(e)),t}k(e){ye(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,r,n=0;for(let o of e)n===t.length?t.push(r=new i(this.O(J()),this.O(J()),this,this.options)):r=t[n],r._$AI(o),n++;n<t.length&&(this._$AR(r&&r._$AB.nextSibling,n),t.length=n)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let r=He(e).nextSibling;He(e).remove(),e=r}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},z=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,r,n,o){this.type=1,this._$AH=C,this._$AN=void 0,this.element=e,this.name=t,this._$AM=n,this.options=o,r.length>2||r[0]!==""||r[1]!==""?(this._$AH=Array(r.length-1).fill(new String),this.strings=r):this._$AH=C}_$AI(e,t=this,r,n){let o=this.strings,u=!1;if(o===void 0)e=I(this,e,t,0),u=!X(e)||e!==this._$AH&&e!==T,u&&(this._$AH=e);else{let h=e,m,S;for(e=o[0],m=0;m<o.length-1;m++)S=I(this,h[r+m],t,m),S===T&&(S=this._$AH[m]),u||=!X(S)||S!==this._$AH[m],S===C?e=C:e!==C&&(e+=(S??"")+o[m+1]),this._$AH[m]=S}u&&!n&&this.j(e)}j(e){e===C?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},se=class extends z{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===C?void 0:e}},ae=class extends z{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==C)}},oe=class extends z{constructor(e,t,r,n,o){super(e,t,r,n,o),this.type=5}_$AI(e,t=this){if((e=I(this,e,t,0)??C)===T)return;let r=this._$AH,n=e===C&&r!==C||e.capture!==r.capture||e.once!==r.once||e.passive!==r.passive,o=e!==C&&(r===C||n);n&&this.element.removeEventListener(this.name,this,r),o&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},le=class{constructor(e,t,r){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=r}get _$AU(){return this._$AM._$AU}_$AI(e){I(this,e)}},Ke={M:be,P:H,A:$e,C:1,L:We,R:ne,D:Fe,V:I,I:j,H:z,N:ae,U:oe,B:se,F:le},vt=ge.litHtmlPolyfillSupport;vt?.(Q,j),(ge.litHtmlVersions??=[]).push("3.3.2");var Ye=(i,e,t)=>{let r=t?.renderBefore??e,n=r._$litPart$;if(n===void 0){let o=t?.renderBefore??null;r._$litPart$=n=new j(e.insertBefore(J(),o),o,void 0,t??{})}return n._$AI(i),n};var Ae=globalThis,R=class extends L{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=Ye(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return T}};R._$litElement$=!0,R.finalized=!0,Ae.litElementHydrateSupport?.({LitElement:R});var gt=Ae.litElementPolyfillSupport;gt?.({LitElement:R});(Ae.litElementVersions??=[]).push("4.2.2");we();function et(i){var e=!1;function t(){e||(e=!0,setTimeout(function(){e=!1,r()},0))}function r(){var h=document.querySelector("bn-context");if(h){var m=getComputedStyle(h),S=h.clientWidth-parseFloat(m.paddingLeft)-parseFloat(m.paddingRight);S<=0||h.querySelectorAll(":scope > bn-layout-page").forEach(function(x){var $=x.offsetWidth,f=x.offsetHeight;if(!($<=0)){var y=Math.min(1,S/$);x.style.setProperty("--bino-fit-scale",String(y)),x.style.setProperty("--bino-fit-w",$+"px"),x.style.setProperty("--bino-fit-h",f+"px")}})}}var n=new ResizeObserver(t);n.observe(i);var o=new ResizeObserver(t);function u(){o.disconnect(),document.querySelectorAll("bn-context > bn-layout-page").forEach(function(h){o.observe(h)}),t()}return{rebind:u,schedule:t}}var D={ATTRIBUTE:1,CHILD:2,PROPERTY:3,BOOLEAN_ATTRIBUTE:4,EVENT:5,ELEMENT:6},tt=i=>(...e)=>({_$litDirective$:i,values:e}),ce=class{constructor(e){}get _$AU(){return this._$AM._$AU}_$AT(e,t,r){this._$Ct=e,this._$AM=t,this._$Ci=r}_$AS(e,t){return this.update(e,t)}update(e,t){return this.render(...t)}};var{I:Yt}=Ke;var rt=i=>i.strings===void 0;var At={},it=(i,e=At)=>i._$AH=e;var k=tt(class extends ce{constructor(i){if(super(i),i.type!==D.PROPERTY&&i.type!==D.ATTRIBUTE&&i.type!==D.BOOLEAN_ATTRIBUTE)throw Error("The `live` directive is not allowed on child or event bindings");if(!rt(i))throw Error("`live` bindings can only contain a single expression")}render(i){return i}update(i,[e]){if(e===T||e===C)return e;let t=i.element,r=i.name;if(i.type===D.PROPERTY){if(e===t[r])return T}else if(i.type===D.BOOLEAN_ATTRIBUTE){if(!!e===t.hasAttribute(r))return T}else if(i.type===D.ATTRIBUTE&&t.getAttribute(r)===e+"")return T;return it(i),e}});var St="Enter a valid value.",xe=class extends R{static properties={routes:{type:Object},queryParams:{type:Array},missingParams:{type:Array},currentPath:{type:String,attribute:"current-path"},readAt:{type:String},mode:{type:String,reflect:!0},open:{type:Boolean,reflect:!0},_loading:{state:!0},_errors:{state:!0},_serverMissing:{state:!0}};static styles=K`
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
    .range-fields {
      display: flex;
      align-items: center;
      gap: var(--bino-space-sm);
    }
    .range-fields .param-input {
      flex: 1;
      min-width: 0;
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
    .read-at {
      margin: 0;
      font-size: var(--bino-font-size-sm);
      color: var(--bino-text-secondary);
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
  `;constructor(){super(),this.routes={},this.queryParams=[],this.missingParams=[],this.currentPath="/",this.readAt="",this.mode="pinned",this.open=!0,this._loading=!1,this._errors=new Set,this._serverMissing=new Set,this._edits=new Map,this._query=""}focusFirst(){var e=this;this.updateComplete.then(function(){var t=e.renderRoot.querySelector(".route-list a, .param-input, .apply-btn");t&&t.focus()})}willUpdate(e){e.has("open")&&(this.inert=!this.open),e.has("missingParams")&&(this._errors=new Set(this.missingParams),this._serverMissing=new Set(this.missingParams))}updateConfig(e){e.routes!==void 0&&(this.routes=e.routes),e.queryParams!==void 0&&(this.queryParams=e.queryParams),e.missingParams!==void 0&&(this.missingParams=e.missingParams),e.currentPath!==void 0&&(this.currentPath=e.currentPath),this.readAt=e.readAt||"",this._edits=new Map,this._query=window.location.search,this.renderRoot.querySelectorAll(".param-input").forEach(function(t){t.validity.badInput&&(t.value="")})}setLoading(e){this._loading=e}render(){var e=Object.keys(this.routes).sort(),t=e.length>0,r=this.queryParams.length>0;this.hidden=!t&&!r;var n=new URLSearchParams(this._query);return M`
      ${this.readAt?M`<p class="read-at">Data read on <time datetime=${this.readAt}>${new Date(this.readAt).toLocaleString("en-GB",{dateStyle:"medium",timeStyle:"short"})}</time></p>`:""}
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
    `}_renderParamGroup(e,t){var r=t.get(e.name),n=null;e.type==="number_range"&&(n=t.get(e.name+"_max")),r===""&&!e.allowEmpty&&(r=null),r===null&&e.default!==void 0&&e.default!==null&&(r=e.default),r=r||"",n=n||"";var o=this._errors.has(e.name),u=o&&this._serverMissing.has(e.name),h="param-"+e.name,m=[e.description?h+"-desc":"",e.optionsFailed?h+"-options":"",o?h+"-error":""].filter(Boolean).join(" ");return M`
      <div class="param-group ${u?"missing":""}">
        <label class="param-label" for=${h}>
          ${e.label||e.name}${e.required?M`<span class="required" aria-hidden="true">*</span>`:""}
        </label>
        ${e.description?M`<p class="param-desc" id="${h}-desc">${e.description}</p>`:""}
        ${e.optionsFailed?M`<p class="param-desc param-options-failed" id="${h}-options">Options could not be loaded.</p>`:""}
        ${this._buildInput(e,r,n,o,m)}
        <p class="param-desc param-error" id="${h}-error" ?hidden=${!o}>${St}</p>
      </div>
    `}_buildInput(e,t,r,n,o){var u=e.type||"string",h=e.options||{},m=n?" invalid":"",S="param-"+e.name,x=n?"true":"false",$=o||C,f=e.required?"true":C,y=this._edits.get(e.name)??t;switch(u){case"number":return M`<input type="number"
          class="param-input${m}" id=${S}
          name=${e.name} .value=${k(y)}
          data-required=${e.required} data-param=${e.name}
          aria-required=${f} aria-invalid=${x} aria-describedby=${$}
          placeholder=${e.default!=null?String(e.default):""}
          min=${h.min??""} max=${h.max??""} step=${h.step??""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;case"number_range":{var _=e.label||e.name,E=this._edits.get(e.name+"_max")??r;if(h.min===void 0||h.max===void 0)return M`
            <div class="range-fields">
              <input type="number" class="param-input${m}"
                id=${S} aria-label="${_} minimum"
                name=${e.name} .value=${k(y)}
                data-required=${e.required} data-param=${e.name}
                aria-required=${f} aria-invalid=${x} aria-describedby=${$}
                placeholder=${e.default??""}
                min=${h.min??""} max=${h.max??""} step=${h.step??""}
                @keypress=${this._onKeypress} @input=${this._onInputChange}>
              <span class="range-sep">to</span>
              <input type="number" class="param-input"
                id="${S}-max" aria-label="${_} maximum"
                name="${e.name}_max" .value=${k(E)}
                data-required="false" data-param=${e.name}
                aria-describedby=${$}
                placeholder=${h.max??""}
                min=${h.min??""} max=${h.max??""} step=${h.step??""}
                @keypress=${this._onKeypress} @input=${this._onInputChange}>
            </div>`;var w=h.min,g=h.max,l=h.step!==void 0?h.step:1,p=y!==""?parseFloat(y):w,s=E!==""?parseFloat(E):g;return M`
          <div class="range-slider-container">
            <div class="range-values">
              <span class="range-value">${p}</span>
              <span class="range-sep">\u2013</span>
              <span class="range-value">${s}</span>
            </div>
            <div class="dual-range">
              <input type="range" class="param-input range-slider range-min${m}"
                id=${S} aria-label="${_} minimum"
                name=${e.name}
                min=${w} max=${g} step=${l} .value=${k(String(p))}
                data-required=${e.required} data-param=${e.name}
                aria-invalid=${x} aria-describedby=${$}
                @input=${this._onRangeInput}>
              <input type="range" class="param-input range-slider range-max"
                id="${S}-max" aria-label="${_} maximum"
                name="${e.name}_max"
                min=${w} max=${g} step=${l} .value=${k(String(s))}
                data-required="false" data-param=${e.name}
                aria-describedby=${$}
                @input=${this._onRangeInput}>
            </div>
          </div>`}case"select":{var a=h.items||[],c=t===""||a.some(d=>d.value===t);return M`
          <select class="param-input param-select${m}" id=${S}
            name=${e.name} data-required=${e.required} data-param=${e.name}
            aria-required=${f} aria-invalid=${x} aria-describedby=${$}
            @keypress=${this._onKeypress} @input=${this._onInputChange}>
            <option value="" .selected=${k(y==="")}>${e.required?"Please choose":"-- Select --"}</option>
            ${c?"":M`<option value=${t} .selected=${k(y===t)}>${t} (not in the list)</option>`}
            ${a.map(d=>M`
              <option value=${d.value} .selected=${k(y===d.value)}>
                ${d.label||d.value}
              </option>
            `)}
          </select>`}case"date":return M`<input type="date" class="param-input${m}" id=${S}
          name=${e.name} .value=${k(y)}
          data-required=${e.required} data-param=${e.name}
          aria-required=${f} aria-invalid=${x} aria-describedby=${$}
          placeholder=${e.default!=null?String(e.default):""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;case"date_time":return M`<input type="datetime-local" class="param-input${m}" id=${S}
          name=${e.name} .value=${k(y)}
          data-required=${e.required} data-param=${e.name}
          aria-required=${f} aria-invalid=${x} aria-describedby=${$}
          placeholder=${e.default!=null?String(e.default):""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;default:return M`<input type="text" class="param-input${m}" id=${S}
          name=${e.name} .value=${k(y)}
          data-required=${e.required} data-param=${e.name}
          aria-required=${f} aria-invalid=${x} aria-describedby=${$}
          placeholder=${e.default!=null?String(e.default):""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`}}_onRouteClick(e,t){e.preventDefault(),this.dispatchEvent(new CustomEvent("bino-navigate",{detail:{path:t},bubbles:!0,composed:!0}))}_onKeypress(e){e.key==="Enter"&&this._onApply()}_onInputChange(e){var t=e.target.dataset.param;if(this._edits.set(e.target.name,e.target.value),this._serverMissing.has(t)){var r=new Set(this._serverMissing);r.delete(t),this._serverMissing=r}if(this._errors.has(t)){var n=new Set(this._errors);n.delete(t),this._errors=n}}_onRangeInput(e){var t=e.target.parentElement.querySelector(".range-min"),r=e.target.parentElement.querySelector(".range-max");parseFloat(t.value)>parseFloat(r.value)&&(e.target===t?t.value=r.value:r.value=t.value),this._onInputChange(e),this.requestUpdate()}_onApply(){var e=this.renderRoot.querySelectorAll(".param-input"),t=new URLSearchParams,r=!0,n=new Set;e.forEach(function(o){var u=o.name,h=o.value.trim(),m=o.dataset.required==="true";m&&!h?(n.add(o.dataset.param),r=!1):h&&t.set(u,h)}),this._errors=n,r&&this.dispatchEvent(new CustomEvent("bino-apply-params",{detail:{params:t},bubbles:!0,composed:!0}))}};customElements.define("bino-control-panel",xe);var F=window.__binoServeConfig||{},he=F.routes||{},ue=F.queryParams||[],V=F.missingParams||[],Z=F.currentPath||"/",nt=F.currentURL||"/",Ee=F.initialContextBase64||"",Pe=class extends R{static properties={narrow:{type:Boolean,reflect:!0},sidebarOpen:{type:Boolean,reflect:!0,attribute:"sidebar-open"},chromeless:{type:Boolean,reflect:!0}};static styles=K`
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
    `}firstUpdated(){this._controlPanel=this.renderRoot.querySelector("bino-control-panel"),this._outlet=this.renderRoot.getElementById("outlet"),this._fit=et(this._outlet),this._controlPanel&&this._controlPanel.updateConfig({routes:he,queryParams:ue,missingParams:V,currentPath:Z,readAt:F.readAt}),this._syncChrome(),this._mq=window.matchMedia("(min-width: 1024px)"),this._mq.addEventListener("change",this._syncMode.bind(this)),this._syncMode(),document.addEventListener("keydown",this._onKeydown.bind(this)),this.addEventListener("bino-apply-params",this._onApplyParams.bind(this)),this.addEventListener("bino-navigate",this._onNavigate.bind(this)),this._initContent()}_syncMode(){var e=this._mq.matches;this.narrow=!e,this.sidebarOpen=e,this._controlPanel&&(this._controlPanel.mode=e?"pinned":"drawer",this._controlPanel.open=this.sidebarOpen)}_syncChrome(){this.chromeless=Object.keys(he).length===0&&ue.length===0}_toggleSidebar(){this.sidebarOpen=!this.sidebarOpen,this._controlPanel&&(this._controlPanel.open=this.sidebarOpen,this.narrow&&this.sidebarOpen&&this._controlPanel.focusFirst())}_closeSidebar(){if(this.sidebarOpen){this.sidebarOpen=!1,this._controlPanel&&(this._controlPanel.open=!1);var e=this.renderRoot.getElementById("sidebar-toggle");e&&e.focus()}}_onKeydown(e){e.key==="Escape"&&this.narrow&&this.sidebarOpen&&this._closeSidebar()}_initContent(){if(V&&V.length>0){document.readyState==="loading"?document.addEventListener("DOMContentLoaded",this._showMissingParamsMessage.bind(this)):this._showMissingParamsMessage();return}var e=this;Promise.resolve().then(()=>(we(),Ze)).then(function(t){t.waitForEngine().then(function(){e._injectInitialContent()})})}_injectInitialContent(){if(Ee){var e=de(Ee),t=new DOMParser;Se(e,t),Ee=null,this._fit.rebind()}}_showMissingParamsMessage(){var e=document.querySelector("bn-context");e&&e.remove();var t=this.querySelector(".bino-missing-params-banner");t&&t.remove();var r=document.createElement("div");r.className="bino-missing-params-banner",r.innerHTML='<div class="bino-missing-icon">\u26A0</div><div class="bino-missing-text"><strong>Required parameters missing</strong><p>Please fill in the required fields marked with <span class="required">*</span> to view the report.</p></div>',this.appendChild(r)}_onApplyParams(e){this.narrow&&this._closeSidebar();var t=e.detail.params,r=Z,n=t.toString();n&&(r+="?"+n),this._navigateTo(r)}_onNavigate(e){this.narrow&&this._closeSidebar();var t=e.detail.path;this._navigateTo(t)}_navigateTo(e){this._loadContent(e,!0)}_loadContent(e,t){var r=this,n=this._loadSeq=(this._loadSeq||0)+1;t||(this._urlAhead=!0);var o=document.querySelector("bn-context");o&&(o.style.opacity="0.5"),this._controlPanel&&this._controlPanel.setLoading(!0);var u=new DOMParser;fetch(e,{headers:{"X-Requested-With":"bino-serve"}}).then(function(h){if(!h.ok)throw new Error("HTTP "+h.status);return h.text()}).then(function(h){if(n===r._loadSeq){var m=u.parseFromString(h,"text/html"),S=m.getElementById("bino-serve-config");if(!S)throw new Error("no config script in response");var x=S.textContent,$=x.match(/window\.__binoServeConfig\s*=\s*(\{[\s\S]*\})\s*;?\s*$/),f={};if($&&$[1])try{f=JSON.parse($[1])}catch(d){console.error("bino: failed to parse config",d)}var y=f.missingParams||[],_=f.queryParams||[],E=f.currentPath||Z,w=f.initialContextBase64||"";V=y,ue=_,Z=E;var g=document.querySelector("bn-context");if(w){var l=de(w),p=u.parseFromString(l,"text/html"),s=p.querySelector("bn-context");if(s){if(g)g.replaceWith(s);else{var a=r.querySelector(".bino-missing-params-banner");a&&a.remove(),r.appendChild(s)}r._fit.rebind(),r._outlet.scrollTop=0}}else V.length>0&&(g&&g.remove(),r._showMissingParamsMessage(),r._outlet.scrollTop=0);t&&history.pushState({url:e},"",e);var c=m.querySelector("title");c&&(document.title=c.textContent),r._controlPanel&&(r._controlPanel.updateConfig({routes:he,queryParams:ue,missingParams:V,currentPath:Z,readAt:f.readAt}),r._controlPanel.setLoading(!1)),r._syncChrome(),r._urlAhead=!1}}).catch(function(h){if(n===r._loadSeq){if(console.error("bino: navigation failed",h),r._controlPanel&&r._controlPanel.setLoading(!1),t&&!r._urlAhead){o&&(o.style.opacity="1"),alert("Failed to load: "+h.message);return}r._showLoadError(h.message),r._urlAhead=!1}})}_showLoadError(e){var t=document.querySelector("bn-context");t&&t.remove();var r=this.querySelector(".bino-missing-params-banner");r&&r.remove();var n=document.createElement("div");n.className="bino-missing-params-banner",n.innerHTML='<div class="bino-missing-icon">\u26A0</div><div class="bino-missing-text"><strong>Failed to load this page</strong><p></p></div>',n.querySelector("p").textContent=e,this.appendChild(n),this._outlet.scrollTop=0,this._controlPanel&&(this._controlPanel.readAt="")}};customElements.define("bino-serve-shell",Pe);document.addEventListener("click",function(i){var e=i.target.closest("a[href]");if(e){var t=e.getAttribute("href");if(!(!t||t.startsWith("http")||t.startsWith("//")||t.startsWith("#"))){var r=new URL(t,window.location.origin),n=r.pathname;if(he.hasOwnProperty(n)){i.preventDefault();var o=document.querySelector("bino-serve-shell");o&&o._navigateTo(n+r.search)}}}});window.addEventListener("popstate",function(i){if(i.state&&i.state.url){var e=document.querySelector("bino-serve-shell");e&&e._loadContent(i.state.url,!1)}});history.state||history.replaceState({url:nt},"",nt);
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
