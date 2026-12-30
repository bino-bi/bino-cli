var ne=globalThis,se=ne.ShadowRoot&&(ne.ShadyCSS===void 0||ne.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,_e=Symbol(),Oe=new WeakMap,X=class{constructor(e,t,r){if(this._$cssResult$=!0,r!==_e)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(se&&e===void 0){let r=t!==void 0&&t.length===1;r&&(e=Oe.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),r&&Oe.set(t,e))}return e}toString(){return this.cssText}},He=n=>new X(typeof n=="string"?n:n+"",void 0,_e),Y=(n,...e)=>{let t=n.length===1?n[0]:e.reduce((r,i,s)=>r+(l=>{if(l._$cssResult$===!0)return l.cssText;if(typeof l=="number")return l;throw Error("Value passed to 'css' function must be a 'css' function result: "+l+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(i)+n[s+1],n[0]);return new X(t,n,_e)},Be=(n,e)=>{if(se)n.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let r=document.createElement("style"),i=ne.litNonce;i!==void 0&&r.setAttribute("nonce",i),r.textContent=t.cssText,n.appendChild(r)}},ye=se?n=>n:n=>n instanceof CSSStyleSheet?(e=>{let t="";for(let r of e.cssRules)t+=r.cssText;return He(t)})(n):n;var{is:dt,defineProperty:ht,getOwnPropertyDescriptor:ct,getOwnPropertyNames:ut,getOwnPropertySymbols:pt,getPrototypeOf:ft}=Object,ae=globalThis,Ue=ae.trustedTypes,mt=Ue?Ue.emptyScript:"",vt=ae.reactiveElementPolyfillSupport,G=(n,e)=>n,$e={toAttribute(n,e){switch(e){case Boolean:n=n?mt:null;break;case Object:case Array:n=n==null?n:JSON.stringify(n)}return n},fromAttribute(n,e){let t=n;switch(e){case Boolean:t=n!==null;break;case Number:t=n===null?null:Number(n);break;case Object:case Array:try{t=JSON.parse(n)}catch{t=null}}return t}},Ne=(n,e)=>!dt(n,e),Ie={attribute:!0,type:String,converter:$e,reflect:!1,useDefault:!1,hasChanged:Ne};Symbol.metadata??=Symbol("metadata"),ae.litPropertyMetadata??=new WeakMap;var H=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=Ie){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let r=Symbol(),i=this.getPropertyDescriptor(e,r,t);i!==void 0&&ht(this.prototype,e,i)}}static getPropertyDescriptor(e,t,r){let{get:i,set:s}=ct(this.prototype,e)??{get(){return this[t]},set(l){this[t]=l}};return{get:i,set(l){let m=i?.call(this);s?.call(this,l),this.requestUpdate(e,m,r)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??Ie}static _$Ei(){if(this.hasOwnProperty(G("elementProperties")))return;let e=ft(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(G("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(G("properties"))){let t=this.properties,r=[...ut(t),...pt(t)];for(let i of r)this.createProperty(i,t[i])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[r,i]of t)this.elementProperties.set(r,i)}this._$Eh=new Map;for(let[t,r]of this.elementProperties){let i=this._$Eu(t,r);i!==void 0&&this._$Eh.set(i,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let r=new Set(e.flat(1/0).reverse());for(let i of r)t.unshift(ye(i))}else e!==void 0&&t.push(ye(e));return t}static _$Eu(e,t){let r=t.attribute;return r===!1?void 0:typeof r=="string"?r:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let r of t.keys())this.hasOwnProperty(r)&&(e.set(r,this[r]),delete this[r]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return Be(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,r){this._$AK(e,r)}_$ET(e,t){let r=this.constructor.elementProperties.get(e),i=this.constructor._$Eu(e,r);if(i!==void 0&&r.reflect===!0){let s=(r.converter?.toAttribute!==void 0?r.converter:$e).toAttribute(t,r.type);this._$Em=e,s==null?this.removeAttribute(i):this.setAttribute(i,s),this._$Em=null}}_$AK(e,t){let r=this.constructor,i=r._$Eh.get(e);if(i!==void 0&&this._$Em!==i){let s=r.getPropertyOptions(i),l=typeof s.converter=="function"?{fromAttribute:s.converter}:s.converter?.fromAttribute!==void 0?s.converter:$e;this._$Em=i;let m=l.fromAttribute(t,s.type);this[i]=m??this._$Ej?.get(i)??m,this._$Em=null}}requestUpdate(e,t,r,i=!1,s){if(e!==void 0){let l=this.constructor;if(i===!1&&(s=this[e]),r??=l.getPropertyOptions(e),!((r.hasChanged??Ne)(s,t)||r.useDefault&&r.reflect&&s===this._$Ej?.get(e)&&!this.hasAttribute(l._$Eu(e,r))))return;this.C(e,t,r)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:r,reflect:i,wrapped:s},l){r&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,l??t??this[e]),s!==!0||l!==void 0)||(this._$AL.has(e)||(this.hasUpdated||r||(t=void 0),this._$AL.set(e,t)),i===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[i,s]of this._$Ep)this[i]=s;this._$Ep=void 0}let r=this.constructor.elementProperties;if(r.size>0)for(let[i,s]of r){let{wrapped:l}=s,m=this[i];l!==!0||this._$AL.has(i)||m===void 0||this.C(i,void 0,s,m)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(r=>r.hostUpdate?.()),this.update(t)):this._$EM()}catch(r){throw e=!1,this._$EM(),r}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};H.elementStyles=[],H.shadowRootOptions={mode:"open"},H[G("elementProperties")]=new Map,H[G("finalized")]=new Map,vt?.({ReactiveElement:H}),(ae.reactiveElementVersions??=[]).push("2.1.2");var Ae=globalThis,ze=n=>n,oe=Ae.trustedTypes,De=oe?oe.createPolicy("lit-html",{createHTML:n=>n}):void 0,xe="$lit$",B=`lit$${Math.random().toFixed(9).slice(2)}$`,Se="?"+B,gt=`<${Se}>`,z=document,Q=()=>z.createComment(""),Z=n=>n===null||typeof n!="object"&&typeof n!="function",Ee=Array.isArray,Xe=n=>Ee(n)||typeof n?.[Symbol.iterator]=="function",we=`[ 	
\f\r]`,J=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,Fe=/-->/g,je=/>/g,I=RegExp(`>|${we}(?:([^\\s"'>=/]+)(${we}*=${we}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),Ve=/'/g,We=/"/g,Ye=/^(?:script|style|textarea|title)$/i,Pe=n=>(e,...t)=>({_$litType$:n,strings:e,values:t}),S=Pe(1),Rt=Pe(2),Lt=Pe(3),k=Symbol.for("lit-noChange"),C=Symbol.for("lit-nothing"),Ke=new WeakMap,N=z.createTreeWalker(z,129);function Ge(n,e){if(!Ee(n)||!n.hasOwnProperty("raw"))throw Error("invalid template strings array");return De!==void 0?De.createHTML(e):e}var Je=(n,e)=>{let t=n.length-1,r=[],i,s=e===2?"<svg>":e===3?"<math>":"",l=J;for(let m=0;m<t;m++){let d=n[m],w,g,v=-1,p=0;for(;p<d.length&&(l.lastIndex=p,g=l.exec(d),g!==null);)p=l.lastIndex,l===J?g[1]==="!--"?l=Fe:g[1]!==void 0?l=je:g[2]!==void 0?(Ye.test(g[2])&&(i=RegExp("</"+g[2],"g")),l=I):g[3]!==void 0&&(l=I):l===I?g[0]===">"?(l=i??J,v=-1):g[1]===void 0?v=-2:(v=l.lastIndex-g[2].length,w=g[1],l=g[3]===void 0?I:g[3]==='"'?We:Ve):l===We||l===Ve?l=I:l===Fe||l===je?l=J:(l=I,i=void 0);let $=l===I&&n[m+1].startsWith("/>")?" ":"";s+=l===J?d+gt:v>=0?(r.push(w),d.slice(0,v)+xe+d.slice(v)+B+$):d+B+(v===-2?m:$)}return[Ge(n,s+(n[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),r]},ee=class n{constructor({strings:e,_$litType$:t},r){let i;this.parts=[];let s=0,l=0,m=e.length-1,d=this.parts,[w,g]=Je(e,t);if(this.el=n.createElement(w,r),N.currentNode=this.el.content,t===2||t===3){let v=this.el.content.firstChild;v.replaceWith(...v.childNodes)}for(;(i=N.nextNode())!==null&&d.length<m;){if(i.nodeType===1){if(i.hasAttributes())for(let v of i.getAttributeNames())if(v.endsWith(xe)){let p=g[l++],$=i.getAttribute(v).split(B),_=/([.?@])?(.*)/.exec(p);d.push({type:1,index:s,name:_[2],strings:$,ctor:_[1]==="."?de:_[1]==="?"?he:_[1]==="@"?ce:F}),i.removeAttribute(v)}else v.startsWith(B)&&(d.push({type:6,index:s}),i.removeAttribute(v));if(Ye.test(i.tagName)){let v=i.textContent.split(B),p=v.length-1;if(p>0){i.textContent=oe?oe.emptyScript:"";for(let $=0;$<p;$++)i.append(v[$],Q()),N.nextNode(),d.push({type:2,index:++s});i.append(v[p],Q())}}}else if(i.nodeType===8)if(i.data===Se)d.push({type:2,index:s});else{let v=-1;for(;(v=i.data.indexOf(B,v+1))!==-1;)d.push({type:7,index:s}),v+=B.length-1}s++}}static createElement(e,t){let r=z.createElement("template");return r.innerHTML=e,r}};function D(n,e,t=n,r){if(e===k)return e;let i=r!==void 0?t._$Co?.[r]:t._$Cl,s=Z(e)?void 0:e._$litDirective$;return i?.constructor!==s&&(i?._$AO?.(!1),s===void 0?i=void 0:(i=new s(n),i._$AT(n,t,r)),r!==void 0?(t._$Co??=[])[r]=i:t._$Cl=i),i!==void 0&&(e=D(n,i._$AS(n,e.values),i,r)),e}var le=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:r}=this._$AD,i=(e?.creationScope??z).importNode(t,!0);N.currentNode=i;let s=N.nextNode(),l=0,m=0,d=r[0];for(;d!==void 0;){if(l===d.index){let w;d.type===2?w=new V(s,s.nextSibling,this,e):d.type===1?w=new d.ctor(s,d.name,d.strings,this,e):d.type===6&&(w=new ue(s,this,e)),this._$AV.push(w),d=r[++m]}l!==d?.index&&(s=N.nextNode(),l++)}return N.currentNode=z,i}p(e){let t=0;for(let r of this._$AV)r!==void 0&&(r.strings!==void 0?(r._$AI(e,r,t),t+=r.strings.length-2):r._$AI(e[t])),t++}},V=class n{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,r,i){this.type=2,this._$AH=C,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=r,this.options=i,this._$Cv=i?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=D(this,e,t),Z(e)?e===C||e==null||e===""?(this._$AH!==C&&this._$AR(),this._$AH=C):e!==this._$AH&&e!==k&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):Xe(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==C&&Z(this._$AH)?this._$AA.nextSibling.data=e:this.T(z.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:r}=e,i=typeof r=="number"?this._$AC(e):(r.el===void 0&&(r.el=ee.createElement(Ge(r.h,r.h[0]),this.options)),r);if(this._$AH?._$AD===i)this._$AH.p(t);else{let s=new le(i,this),l=s.u(this.options);s.p(t),this.T(l),this._$AH=s}}_$AC(e){let t=Ke.get(e.strings);return t===void 0&&Ke.set(e.strings,t=new ee(e)),t}k(e){Ee(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,r,i=0;for(let s of e)i===t.length?t.push(r=new n(this.O(Q()),this.O(Q()),this,this.options)):r=t[i],r._$AI(s),i++;i<t.length&&(this._$AR(r&&r._$AB.nextSibling,i),t.length=i)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let r=ze(e).nextSibling;ze(e).remove(),e=r}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},F=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,r,i,s){this.type=1,this._$AH=C,this._$AN=void 0,this.element=e,this.name=t,this._$AM=i,this.options=s,r.length>2||r[0]!==""||r[1]!==""?(this._$AH=Array(r.length-1).fill(new String),this.strings=r):this._$AH=C}_$AI(e,t=this,r,i){let s=this.strings,l=!1;if(s===void 0)e=D(this,e,t,0),l=!Z(e)||e!==this._$AH&&e!==k,l&&(this._$AH=e);else{let m=e,d,w;for(e=s[0],d=0;d<s.length-1;d++)w=D(this,m[r+d],t,d),w===k&&(w=this._$AH[d]),l||=!Z(w)||w!==this._$AH[d],w===C?e=C:e!==C&&(e+=(w??"")+s[d+1]),this._$AH[d]=w}l&&!i&&this.j(e)}j(e){e===C?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},de=class extends F{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===C?void 0:e}},he=class extends F{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==C)}},ce=class extends F{constructor(e,t,r,i,s){super(e,t,r,i,s),this.type=5}_$AI(e,t=this){if((e=D(this,e,t,0)??C)===k)return;let r=this._$AH,i=e===C&&r!==C||e.capture!==r.capture||e.once!==r.once||e.passive!==r.passive,s=e!==C&&(r===C||i);i&&this.element.removeEventListener(this.name,this,r),s&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},ue=class{constructor(e,t,r){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=r}get _$AU(){return this._$AM._$AU}_$AI(e){D(this,e)}},Qe={M:xe,P:B,A:Se,C:1,L:Je,R:le,D:Xe,V:D,I:V,H:F,N:he,U:ce,B:de,F:ue},bt=Ae.litHtmlPolyfillSupport;bt?.(ee,V),(Ae.litHtmlVersions??=[]).push("3.3.2");var pe=(n,e,t)=>{let r=t?.renderBefore??e,i=r._$litPart$;if(i===void 0){let s=t?.renderBefore??null;r._$litPart$=i=new V(e.insertBefore(Q(),s),s,void 0,t??{})}return i._$AI(n),i};var Te=globalThis,O=class extends H{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=pe(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return k}};O._$litElement$=!0,O.finalized=!0,Te.litElementHydrateSupport?.({LitElement:O});var _t=Te.litElementPolyfillSupport;_t?.({LitElement:O});(Te.litElementVersions??=[]).push("4.2.2");var U={ATTRIBUTE:1,CHILD:2,PROPERTY:3,BOOLEAN_ATTRIBUTE:4,EVENT:5,ELEMENT:6},fe=n=>(...e)=>({_$litDirective$:n,values:e}),W=class{constructor(e){}get _$AU(){return this._$AM._$AU}_$AT(e,t,r){this._$Ct=e,this._$AM=t,this._$Ci=r}_$AS(e,t){return this.update(e,t)}update(e,t){return this.render(...t)}};var Ze="important",yt=" !"+Ze,et=fe(class extends W{constructor(n){if(super(n),n.type!==U.ATTRIBUTE||n.name!=="style"||n.strings?.length>2)throw Error("The `styleMap` directive must be used in the `style` attribute and must be the only part in the attribute.")}render(n){return Object.keys(n).reduce((e,t)=>{let r=n[t];return r==null?e:e+`${t=t.includes("-")?t:t.replace(/(?:^(webkit|moz|ms|o)|)(?=[A-Z])/g,"-$&").toLowerCase()}:${r};`},"")}update(n,[e]){let{style:t}=n.element;if(this.ft===void 0)return this.ft=new Set(Object.keys(e)),this.render(e);for(let r of this.ft)e[r]==null&&(this.ft.delete(r),r.includes("-")?t.removeProperty(r):t[r]=null);for(let r in e){let i=e[r];if(i!=null){this.ft.add(r);let s=typeof i=="string"&&i.endsWith(yt);r.includes("-")||s?t.setProperty(r,s?i.slice(0,-11):i,s?Ze:""):t[r]=i}}return k}});var tt=(function(){"use strict";let n=()=>{},e={morphStyle:"outerHTML",callbacks:{beforeNodeAdded:n,afterNodeAdded:n,beforeNodeMorphed:n,afterNodeMorphed:n,beforeNodeRemoved:n,afterNodeRemoved:n,beforeAttributeUpdated:n},head:{style:"merge",shouldPreserve:p=>p.getAttribute("im-preserve")==="true",shouldReAppend:p=>p.getAttribute("im-re-append")==="true",shouldRemove:n,afterHeadMorphed:n},restoreFocus:!0};function t(p,$,_={}){p=g(p);let P=v($),T=w(p,P,_),A=i(T,()=>m(T,p,P,h=>h.morphStyle==="innerHTML"?(s(h,p,P),Array.from(p.childNodes)):r(h,p,P)));return T.pantry.remove(),A}function r(p,$,_){let P=v($);return s(p,P,_,$,$.nextSibling),Array.from(P.childNodes)}function i(p,$){if(!p.config.restoreFocus)return $();let _=document.activeElement;if(!(_ instanceof HTMLInputElement||_ instanceof HTMLTextAreaElement))return $();let{id:P,selectionStart:T,selectionEnd:A}=_,h=$();return P&&P!==document.activeElement?.getAttribute("id")&&(_=p.target.querySelector(`[id="${P}"]`),_?.focus()),_&&!_.selectionEnd&&A&&_.setSelectionRange(T,A),h}let s=(function(){function p(a,o,u,c=null,b=null){o instanceof HTMLTemplateElement&&u instanceof HTMLTemplateElement&&(o=o.content,u=u.content),c||=o.firstChild;for(let y of u.childNodes){if(c&&c!=b){let E=_(a,y,c,b);if(E){E!==c&&T(a,c,E),l(E,y,a),c=E.nextSibling;continue}}if(y instanceof Element){let E=y.getAttribute("id");if(a.persistentIds.has(E)){let L=A(o,E,c,a);l(L,y,a),c=L.nextSibling;continue}}let x=$(o,y,c,a);x&&(c=x.nextSibling)}for(;c&&c!=b;){let y=c;c=c.nextSibling,P(a,y)}}function $(a,o,u,c){if(c.callbacks.beforeNodeAdded(o)===!1)return null;if(c.idMap.has(o)){let b=document.createElement(o.tagName);return a.insertBefore(b,u),l(b,o,c),c.callbacks.afterNodeAdded(b),b}else{let b=document.importNode(o,!0);return a.insertBefore(b,u),c.callbacks.afterNodeAdded(b),b}}let _=(function(){function a(c,b,y,x){let E=null,L=b.nextSibling,qe=0,q=y;for(;q&&q!=x;){if(u(q,b)){if(o(c,q,b))return q;E===null&&(c.idMap.has(q)||(E=q))}if(E===null&&L&&u(q,L)&&(qe++,L=L.nextSibling,qe>=2&&(E=void 0)),c.activeElementAndParents.includes(q))break;q=q.nextSibling}return E||null}function o(c,b,y){let x=c.idMap.get(b),E=c.idMap.get(y);if(!E||!x)return!1;for(let L of x)if(E.has(L))return!0;return!1}function u(c,b){let y=c,x=b;return y.nodeType===x.nodeType&&y.tagName===x.tagName&&(!y.getAttribute?.("id")||y.getAttribute?.("id")===x.getAttribute?.("id"))}return a})();function P(a,o){if(a.idMap.has(o))f(a.pantry,o,null);else{if(a.callbacks.beforeNodeRemoved(o)===!1)return;o.parentNode?.removeChild(o),a.callbacks.afterNodeRemoved(o)}}function T(a,o,u){let c=o;for(;c&&c!==u;){let b=c;c=c.nextSibling,P(a,b)}return c}function A(a,o,u,c){let b=c.target.getAttribute?.("id")===o&&c.target||c.target.querySelector(`[id="${o}"]`)||c.pantry.querySelector(`[id="${o}"]`);return h(b,c),f(a,b,u),b}function h(a,o){let u=a.getAttribute("id");for(;a=a.parentNode;){let c=o.idMap.get(a);c&&(c.delete(u),c.size||o.idMap.delete(a))}}function f(a,o,u){if(a.moveBefore)try{a.moveBefore(o,u)}catch{a.insertBefore(o,u)}else a.insertBefore(o,u)}return p})(),l=(function(){function p(h,f,a){return a.ignoreActive&&h===document.activeElement?null:(a.callbacks.beforeNodeMorphed(h,f)===!1||(h instanceof HTMLHeadElement&&a.head.ignore||(h instanceof HTMLHeadElement&&a.head.style!=="morph"?d(h,f,a):($(h,f,a),A(h,a)||s(a,h,f))),a.callbacks.afterNodeMorphed(h,f)),h)}function $(h,f,a){let o=f.nodeType;if(o===1){let u=h,c=f,b=u.attributes,y=c.attributes;for(let x of y)T(x.name,u,"update",a)||u.getAttribute(x.name)!==x.value&&u.setAttribute(x.name,x.value);for(let x=b.length-1;0<=x;x--){let E=b[x];if(E&&!c.hasAttribute(E.name)){if(T(E.name,u,"remove",a))continue;u.removeAttribute(E.name)}}A(u,a)||_(u,c,a)}(o===8||o===3)&&h.nodeValue!==f.nodeValue&&(h.nodeValue=f.nodeValue)}function _(h,f,a){if(h instanceof HTMLInputElement&&f instanceof HTMLInputElement&&f.type!=="file"){let o=f.value,u=h.value;P(h,f,"checked",a),P(h,f,"disabled",a),f.hasAttribute("value")?u!==o&&(T("value",h,"update",a)||(h.setAttribute("value",o),h.value=o)):T("value",h,"remove",a)||(h.value="",h.removeAttribute("value"))}else if(h instanceof HTMLOptionElement&&f instanceof HTMLOptionElement)P(h,f,"selected",a);else if(h instanceof HTMLTextAreaElement&&f instanceof HTMLTextAreaElement){let o=f.value,u=h.value;if(T("value",h,"update",a))return;o!==u&&(h.value=o),h.firstChild&&h.firstChild.nodeValue!==o&&(h.firstChild.nodeValue=o)}}function P(h,f,a,o){let u=f[a],c=h[a];if(u!==c){let b=T(a,h,"update",o);b||(h[a]=f[a]),u?b||h.setAttribute(a,""):T(a,h,"remove",o)||h.removeAttribute(a)}}function T(h,f,a,o){return h==="value"&&o.ignoreActiveValue&&f===document.activeElement?!0:o.callbacks.beforeAttributeUpdated(h,f,a)===!1}function A(h,f){return!!f.ignoreActiveValue&&h===document.activeElement&&h!==document.body}return p})();function m(p,$,_,P){if(p.head.block){let T=$.querySelector("head"),A=_.querySelector("head");if(T&&A){let h=d(T,A,p);return Promise.all(h).then(()=>{let f=Object.assign(p,{head:{block:!1,ignore:!0}});return P(f)})}}return P(p)}function d(p,$,_){let P=[],T=[],A=[],h=[],f=new Map;for(let o of $.children)f.set(o.outerHTML,o);for(let o of p.children){let u=f.has(o.outerHTML),c=_.head.shouldReAppend(o),b=_.head.shouldPreserve(o);u||b?c?T.push(o):(f.delete(o.outerHTML),A.push(o)):_.head.style==="append"?c&&(T.push(o),h.push(o)):_.head.shouldRemove(o)!==!1&&T.push(o)}h.push(...f.values());let a=[];for(let o of h){let u=document.createRange().createContextualFragment(o.outerHTML).firstChild;if(_.callbacks.beforeNodeAdded(u)!==!1){if("href"in u&&u.href||"src"in u&&u.src){let c,b=new Promise(function(y){c=y});u.addEventListener("load",function(){c()}),a.push(b)}p.appendChild(u),_.callbacks.afterNodeAdded(u),P.push(u)}}for(let o of T)_.callbacks.beforeNodeRemoved(o)!==!1&&(p.removeChild(o),_.callbacks.afterNodeRemoved(o));return _.head.afterHeadMorphed(p,{added:P,kept:A,removed:T}),a}let w=(function(){function p(a,o,u){let{persistentIds:c,idMap:b}=h(a,o),y=$(u),x=y.morphStyle||"outerHTML";if(!["innerHTML","outerHTML"].includes(x))throw`Do not understand how to morph style ${x}`;return{target:a,newContent:o,config:y,morphStyle:x,ignoreActive:y.ignoreActive,ignoreActiveValue:y.ignoreActiveValue,restoreFocus:y.restoreFocus,idMap:b,persistentIds:c,pantry:_(),activeElementAndParents:P(a),callbacks:y.callbacks,head:y.head}}function $(a){let o=Object.assign({},e);return Object.assign(o,a),o.callbacks=Object.assign({},e.callbacks,a.callbacks),o.head=Object.assign({},e.head,a.head),o}function _(){let a=document.createElement("div");return a.hidden=!0,document.body.insertAdjacentElement("afterend",a),a}function P(a){let o=[],u=document.activeElement;if(u?.tagName!=="BODY"&&a.contains(u))for(;u&&(o.push(u),u!==a);)u=u.parentElement;return o}function T(a){let o=Array.from(a.querySelectorAll("[id]"));return a.getAttribute?.("id")&&o.push(a),o}function A(a,o,u,c){for(let b of c){let y=b.getAttribute("id");if(o.has(y)){let x=b;for(;x;){let E=a.get(x);if(E==null&&(E=new Set,a.set(x,E)),E.add(y),x===u)break;x=x.parentElement}}}}function h(a,o){let u=T(a),c=T(o),b=f(u,c),y=new Map;A(y,b,a,u);let x=o.__idiomorphRoot||o;return A(y,b,x,c),{persistentIds:b,idMap:y}}function f(a,o){let u=new Set,c=new Map;for(let{id:y,tagName:x}of a)c.has(y)?u.add(y):c.set(y,x);let b=new Set;for(let{id:y,tagName:x}of o)b.has(y)?u.add(y):c.get(y)===x&&b.add(y);for(let y of u)b.delete(y);return b}return p})(),{normalizeElement:g,normalizeParent:v}=(function(){let p=new WeakSet;function $(A){return A instanceof Document?A.documentElement:A}function _(A){if(A==null)return document.createElement("div");if(typeof A=="string")return _(T(A));if(p.has(A))return A;if(A instanceof Node){if(A.parentNode)return new P(A);{let h=document.createElement("div");return h.append(A),h}}else{let h=document.createElement("div");for(let f of[...A])h.append(f);return h}}class P{constructor(h){this.originalNode=h,this.realParentNode=h.parentNode,this.previousSibling=h.previousSibling,this.nextSibling=h.nextSibling}get childNodes(){let h=[],f=this.previousSibling?this.previousSibling.nextSibling:this.realParentNode.firstChild;for(;f&&f!=this.nextSibling;)h.push(f),f=f.nextSibling;return h}querySelectorAll(h){return this.childNodes.reduce((f,a)=>{if(a instanceof Element){a.matches(h)&&f.push(a);let o=a.querySelectorAll(h);for(let u=0;u<o.length;u++)f.push(o[u])}return f},[])}insertBefore(h,f){return this.realParentNode.insertBefore(h,f)}moveBefore(h,f){return this.realParentNode.moveBefore(h,f)}get __idiomorphRoot(){return this.originalNode}}function T(A){let h=new DOMParser,f=A.replace(/<svg(\s[^>]*>|>)([\s\S]*?)<\/svg>/gim,"");if(f.match(/<\/html>/)||f.match(/<\/head>/)||f.match(/<\/body>/)){let a=h.parseFromString(A,"text/html");if(f.match(/<\/html>/))return p.add(a),a;{let o=a.firstChild;return o&&p.add(o),o}}else{let o=h.parseFromString("<body><template>"+A+"</template></body>","text/html").body.querySelector("template").content;return p.add(o),o}}return{normalizeElement:$,normalizeParent:_}})();return{morph:t,defaults:e}})();function Ce(n){if(!n)return"";try{return new TextDecoder("utf-8").decode(Uint8Array.from(atob(n),function(e){return e.charCodeAt(0)}))}catch(e){return console.error("bino: decode failed",e),""}}function rt(){return customElements.get("bn-context")?Promise.resolve():customElements.whenDefined("bn-context")}function it(n,e){if(!n)return console.debug("bino: swapContext skipped - empty html"),!1;e||(e=new DOMParser);var t=e.parseFromString(n,"text/html"),r=t.querySelector("bn-context"),i=document.querySelector("bn-context");return r?i?($t(i,r),tt.morph(i,r.innerHTML,{morphStyle:"innerHTML",callbacks:{beforeAttributeUpdated:function(s,l,m){if(s==="class"&&l.tagName&&l.tagName.includes("-"))return!1}}}),!0):(console.debug("bino: swapContext skipped - live DOM has no <bn-context>"),!1):(console.debug("bino: swapContext skipped - incoming HTML has no <bn-context>"),!1)}function $t(n,e){for(var t=0;t<e.attributes.length;t++){var r=e.attributes[t];r.name!=="class"&&n.getAttribute(r.name)!==r.value&&n.setAttribute(r.name,r.value)}for(var i=n.attributes.length-1;i>=0;i--){var s=n.attributes[i].name;s!=="class"&&(e.hasAttribute(s)||n.removeAttribute(s))}}function nt(n){var e=!1;function t(){e||(e=!0,setTimeout(function(){e=!1,r()},0))}function r(){document.querySelectorAll("bn-context").forEach(i)}function i(d){var w=getComputedStyle(d),g=d.clientWidth-parseFloat(w.paddingLeft)-parseFloat(w.paddingRight);if(!(g<=0)){var v=d.querySelectorAll(":scope > bn-layout-page");v.forEach(function(p){var $=p.offsetWidth,_=p.offsetHeight;if(!($<=0)){p.style.setProperty("--bino-fit-scale",String(Math.min(1,g/$))),p.style.setProperty("--bino-fit-w",$+"px"),p.style.setProperty("--bino-fit-h",_+"px");var P=Math.min(v[0].offsetWidth/$,v[0].offsetHeight/_);p.style.setProperty("--bino-print-zoom",String(P<1?P*.99:1))}})}}var s=new ResizeObserver(t);s.observe(n);var l=new ResizeObserver(t);function m(){l.disconnect(),document.querySelectorAll("bn-context > bn-layout-page").forEach(function(d){l.observe(d)}),r()}return{rebind:m,schedule:t}}function ke(n,e){return new Promise(function(t){var r=performance.now(),i=r,s=[];function l(){var m=performance.now(),{geometry:d,loads:w}=wt(n);(w||d.length!==s.length||d.some(function(p,$){return p!==s[$]}))&&(s=d,i=m);var g=n.querySelector("bn-layout-page"),v=m-i>=60&&(!g||g.offsetWidth>0);v||m-r>=2e3||e?.aborted?t():setTimeout(l,16)}l()})}function wt(n){var e=n.getBoundingClientRect(),t=[],r=document.fonts.status==="loading";function i(s){s.querySelectorAll("*").forEach(function(l){var m=l.getBoundingClientRect();t.push(Math.round((m.x-e.x)*100),Math.round((m.y-e.y)*100),Math.round(m.width*100),Math.round(m.height*100)),(l.complete===!1||l.componentOnReady&&!l.classList.contains("hydrated"))&&(r=!0),l.shadowRoot&&i(l.shadowRoot)})}return i(n),{geometry:t,loads:r}}var{I:sr}=Qe;var st=n=>n.strings===void 0;var At={},at=(n,e=At)=>n._$AH=e;var M=fe(class extends W{constructor(n){if(super(n),n.type!==U.PROPERTY&&n.type!==U.ATTRIBUTE&&n.type!==U.BOOLEAN_ATTRIBUTE)throw Error("The `live` directive is not allowed on child or event bindings");if(!st(n))throw Error("`live` bindings can only contain a single expression")}render(n){return n}update(n,[e]){if(e===k||e===C)return e;let t=n.element,r=n.name;if(n.type===U.PROPERTY){if(e===t[r])return k}else if(n.type===U.BOOLEAN_ATTRIBUTE){if(!!e===t.hasAttribute(r))return k}else if(n.type===U.ATTRIBUTE&&t.getAttribute(r)===e+"")return k;return at(n),e}});var xt="Enter a valid value.",Me=class extends O{static properties={routes:{type:Object},queryParams:{type:Array},missingParams:{type:Array},invalidParams:{type:Array},currentPath:{type:String,attribute:"current-path"},query:{type:String},readAt:{type:String},mode:{type:String,reflect:!0},open:{type:Boolean,reflect:!0},_loading:{state:!0},_errors:{state:!0},_serverMissing:{state:!0}};static styles=Y`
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
    .param-checks {
      display: flex;
      flex-direction: column;
      gap: var(--bino-space-xs);
    }
    .param-check {
      display: flex;
      align-items: center;
      gap: var(--bino-space-sm);
      min-height: 24px;
      font-size: var(--bino-font-size-md);
      overflow-wrap: anywhere;
      cursor: pointer;
    }
    .param-check input {
      flex: none;
      margin: 0;
      width: 1rem;
      height: 1rem;
      accent-color: var(--bino-primary);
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
      .apply-btn,
      .param-check {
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
  `;constructor(){super(),this.routes={},this.queryParams=[],this.missingParams=[],this.invalidParams=[],this.currentPath="/",this.readAt="",this.mode="pinned",this.open=!0,this._loading=!1,this._errors=new Set,this._serverMissing=new Set,this._edits=new Map,this.query=""}focusFirst(){var e=this;this.updateComplete.then(function(){var t=e.renderRoot.querySelector(".route-list a, .param-input, .param-check input, .apply-btn");t&&t.focus()})}willUpdate(e){e.has("open")&&(this.inert=!this.open),e.has("missingParams")&&(this._errors=new Set(this.missingParams),this._serverMissing=new Set(this.missingParams))}updateConfig(e){e.routes!==void 0&&(this.routes=e.routes),e.queryParams!==void 0&&(this.queryParams=e.queryParams),e.missingParams!==void 0&&(this.missingParams=e.missingParams),e.invalidParams!==void 0&&(this.invalidParams=e.invalidParams),e.currentPath!==void 0&&(this.currentPath=e.currentPath),this.readAt=e.readAt||"",this._edits=new Map,e.query!==void 0&&(this.query=e.query),this.renderRoot.querySelectorAll(".param-input").forEach(function(t){t.validity.badInput&&(t.value="")})}setLoading(e){this._loading=e}render(){var e=Object.keys(this.routes).sort(),t=e.length>0,r=this.queryParams.length>0;this.hidden=!t&&!r;var i=new URLSearchParams(this.query);return S`
      ${this.readAt?S`<p class="read-at">Data read on <time datetime=${this.readAt}>${new Date(this.readAt).toLocaleString("en-GB",{dateStyle:"medium",timeStyle:"short"})}</time></p>`:""}
      ${t?this._renderNavigation(e):""}
      ${r?this._renderParams(i):""}
    `}_renderNavigation(e){return S`
      <div class="sitemap">
        <h3>Navigation</h3>
        <ul class="route-list">
          ${e.map(t=>{var r=this.routes[t]||t,i=t===this.currentPath;return S`
              <li class=${i?"active":""}>
                <a href=${t} @click=${s=>this._onRouteClick(s,t)}>${r}</a>
              </li>
            `})}
        </ul>
      </div>
    `}_renderParams(e){return S`
      <h3>Parameters</h3>
      ${this.queryParams.map(t=>this._renderParamGroup(t,e))}
      <button type="button" class="apply-btn"
        ?disabled=${this._loading}
        @click=${this._onApply}>
        ${this._loading?"Loading...":"Apply"}
      </button>
    `}_renderParamGroup(e,t){var r=t.get(e.name),i=null;e.type==="number_range"&&(i=t.get(e.name+"_max")),r===""&&!e.allowEmpty&&(r=null),r===null&&e.default!==void 0&&e.default!==null&&(r=e.default),r=r||"",i=i||"";var s=this._errors.has(e.name),l=s&&this._serverMissing.has(e.name),m=l&&this.invalidParams.find(v=>v.name===e.name),d="param-"+e.name,w=[e.description?d+"-desc":"",e.optionsFailed?d+"-options":"",s?d+"-error":""].filter(Boolean).join(" "),g=S`${e.label||e.name}${e.required?S`<span class="required" aria-hidden="true">*</span>`:""}`;return S`
      <div class="param-group ${l?"missing":""}">
        ${e.multiple?S`<span class="param-label" id="${d}-label">${g}</span>`:S`<label class="param-label" for=${d}>${g}</label>`}
        ${e.description?S`<p class="param-desc" id="${d}-desc">${e.description}</p>`:""}
        ${e.optionsFailed?S`<p class="param-desc param-options-failed" id="${d}-options">Options could not be loaded.</p>`:""}
        ${e.multiple?this._buildChecks(e,t,w):this._buildInput(e,r,i,s,w,m)}
        <p class="param-desc param-error" id="${d}-error" ?hidden=${!s}>${m?m.reason:xt}</p>
      </div>
    `}_buildChecks(e,t,r){var i="param-"+e.name,s=t.getAll(e.name),l=s.filter(Boolean);!l.length&&!(s.length&&e.allowEmpty)&&(l=(e.defaults||[]).filter(Boolean));var m=this._edits.get(e.name)??l,d=(e.options?.items||[]).filter(g=>g.value),w=[...new Set(l)].filter(g=>!d.some(v=>v.value===g)).map(g=>({value:g,label:g+(e.optionsFailed?"":" (not in the list)")}));return S`
      <div class="param-checks" id=${i} role="group" aria-labelledby="${i}-label" aria-describedby=${r||C}
        data-required=${e.required} data-param=${e.name} data-sent=${s.length>0}>
        ${w.concat(d).map(g=>S`
          <label class="param-check">
            <input type="checkbox" name=${e.name} value=${g.value} .checked=${M(m.includes(g.value))}
              data-param=${e.name} @keypress=${this._onKeypress} @change=${v=>this._onCheck(v,l)}>
            ${g.label||g.value}
          </label>
        `)}
        ${m.length?"":S`<p class="param-desc">No selection</p>`}
      </div>`}_buildInput(e,t,r,i,s,l){var m=e.type||"string",d=e.options||{},w=i?" invalid":"",g="param-"+e.name,v=i?"true":"false",p=s||C,$=e.required?"true":C,_=this._edits.get(e.name)??t;switch(m){case"number":return S`<input type="number"
          class="param-input${w}" id=${g}
          name=${e.name} .value=${M(_)}
          data-required=${e.required} data-param=${e.name}
          aria-required=${$} aria-invalid=${v} aria-describedby=${p}
          placeholder=${e.default!=null?String(e.default):""}
          min=${d.min??""} max=${d.max??""} step=${d.step??""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;case"number_range":{var P=e.label||e.name,T=this._edits.get(e.name+"_max")??r;if(d.min===void 0||d.max===void 0){var A=l&&l.value!==t,h=i&&!(A&&l.value===r);return S`
            <div class="range-fields">
              <input type="number" class="param-input${h?" invalid":""}"
                id=${g} aria-label="${P} minimum"
                name=${e.name} .value=${M(_)}
                data-required=${e.required} data-param=${e.name}
                aria-required=${$} aria-invalid=${h?"true":"false"} aria-describedby=${p}
                placeholder=${e.default??""}
                min=${d.min??""} max=${d.max??""} step=${d.step??""}
                @keypress=${this._onKeypress} @input=${this._onInputChange}>
              <span class="range-sep">to</span>
              <input type="number" class="param-input${A?" invalid":""}"
                id="${g}-max" aria-label="${P} maximum"
                name="${e.name}_max" .value=${M(T)}
                data-required="false" data-param=${e.name}
                aria-invalid=${A?"true":"false"} aria-describedby=${p}
                placeholder=${d.max??""}
                min=${d.min??""} max=${d.max??""} step=${d.step??""}
                @keypress=${this._onKeypress} @input=${this._onInputChange}>
            </div>`}var f=d.min,a=d.max,o=d.step!==void 0?d.step:1,u=(E,L)=>isNaN(parseFloat(E))?L:Math.min(Math.max(parseFloat(E),f),a),c=u(_,f),b=u(T,a);return S`
          <div class="range-slider-container">
            <div class="range-values">
              <span class="range-value">${c}</span>
              <span class="range-sep">\u2013</span>
              <span class="range-value">${b}</span>
            </div>
            <div class="dual-range">
              <input type="range" class="param-input range-slider range-min${w}"
                id=${g} aria-label="${P} minimum"
                name=${e.name}
                min=${f} max=${a} step=${o} .value=${M(String(c))}
                data-required=${e.required} data-param=${e.name}
                aria-invalid=${v} aria-describedby=${p}
                @input=${this._onRangeInput}>
              <input type="range" class="param-input range-slider range-max"
                id="${g}-max" aria-label="${P} maximum"
                name="${e.name}_max"
                min=${f} max=${a} step=${o} .value=${M(String(b))}
                data-required="false" data-param=${e.name}
                aria-describedby=${p}
                @input=${this._onRangeInput}>
            </div>
          </div>`}case"select":{var y=d.items||[],x=t===""||y.some(E=>E.value===t);return S`
          <select class="param-input param-select${w}" id=${g}
            name=${e.name} data-required=${e.required} data-param=${e.name}
            aria-required=${$} aria-invalid=${v} aria-describedby=${p}
            @keypress=${this._onKeypress} @input=${this._onInputChange}>
            <option value="" .selected=${M(_==="")}>${e.required?"Please choose":"-- Select --"}</option>
            ${x?"":S`<option value=${t} .selected=${M(_===t)}>${t}${e.optionsFailed?"":" (not in the list)"}</option>`}
            ${y.map(E=>S`
              <option value=${E.value} .selected=${M(_===E.value)}>
                ${E.label||E.value}
              </option>
            `)}
          </select>`}case"date":return S`<input type="date" class="param-input${w}" id=${g}
          name=${e.name} .value=${M(_)}
          data-required=${e.required} data-param=${e.name}
          aria-required=${$} aria-invalid=${v} aria-describedby=${p}
          placeholder=${e.default!=null?String(e.default):""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;case"date_time":return S`<input type="datetime-local" class="param-input${w}" id=${g}
          name=${e.name} .value=${M(_)}
          data-required=${e.required} data-param=${e.name}
          aria-required=${$} aria-invalid=${v} aria-describedby=${p}
          placeholder=${e.default!=null?String(e.default):""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;default:return S`<input type="text" class="param-input${w}" id=${g}
          name=${e.name} .value=${M(_)}
          data-required=${e.required} data-param=${e.name}
          aria-required=${$} aria-invalid=${v} aria-describedby=${p}
          placeholder=${e.default!=null?String(e.default):""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`}}_onRouteClick(e,t){e.preventDefault(),this.dispatchEvent(new CustomEvent("bino-navigate",{detail:{path:t},bubbles:!0,composed:!0}))}_onKeypress(e){e.key==="Enter"&&this._onApply()}_onInputChange(e){var t=e.target.dataset.param;if(this._edits.set(e.target.name,e.target.value),this._serverMissing.has(t)){var r=new Set(this._serverMissing);r.delete(t),this._serverMissing=r}if(this._errors.has(t)){var i=new Set(this._errors);i.delete(t),this._errors=i}}_onCheck(e,t){var{name:r,value:i,checked:s}=e.target,l=(this._edits.get(r)??t).filter(m=>m!==i);this._onInputChange(e),this._edits.set(r,s?l.concat(i):l),this.requestUpdate()}_onRangeInput(e){var t=e.target.parentElement.querySelector(".range-min"),r=e.target.parentElement.querySelector(".range-max");parseFloat(t.value)>parseFloat(r.value)&&(e.target===t?t.value=r.value:r.value=t.value),this._onInputChange(e),this.requestUpdate()}_onApply(){var e=this.renderRoot.querySelectorAll(".param-input, .param-checks"),t=new URLSearchParams,r=m=>this.queryParams.some(d=>d.name===m&&d.allowEmpty),i=m=>this._edits.has(m),s=!0,l=new Set;e.forEach(function(m){if(m.matches(".param-checks")){var d=m.dataset.param,w=new Set(Array.from(m.querySelectorAll(":checked"),$=>$.value));w.forEach($=>t.append(d,$)),!w.size&&m.dataset.required==="true"?(l.add(d),s=!1):!w.size&&r(d)&&(i(d)||m.dataset.sent==="true")&&t.set(d,"");return}var g=m.name,v=m.value.trim(),p=m.dataset.required==="true";p&&!v?(l.add(m.dataset.param),s=!1):v&&t.set(g,v)}),this._errors=l,s&&this.dispatchEvent(new CustomEvent("bino-apply-params",{detail:{params:t},bubbles:!0,composed:!0}))}};customElements.define("bino-control-panel",Me);var R=window.__binoServeConfig||{},re=R.routes||{},me=R.queryParams||[],te=R.missingParams||[],K=R.invalidParams||[],j=R.currentPath||"/",St=R.currentURL||"/",Re=R.readAt,ve=R.initialContextBase64||"";function ge(){return window.location.pathname+window.location.search}function be(n){return new URL(n,window.location.origin).pathname}function Et(){for(var n=document.activeElement;n?.shadowRoot?.activeElement;)n=n.shadowRoot.activeElement;return n}function ot(n){return new Promise(function(e){setTimeout(e,n)})}function ie(n,e,t){return Object.assign(new Error(n),{help:e,id:t})}async function lt(n,e){try{var t=await fetch(n,{headers:{"X-Requested-With":"bino-serve"},signal:e});return{response:t,text:await t.text()}}catch{throw ie("The server did not answer.")}}async function Pt(n,e){await Promise.all(Array.from(n.querySelectorAll("bn-dataset[src], bn-datasource[src]"),async function(t){var r=await lt(t.getAttribute("src"),e);r.response.ok&&(t.textContent=r.text,t.removeAttribute("src"))}))}var Le=class extends O{static properties={narrow:{type:Boolean,reflect:!0},sidebarOpen:{type:Boolean,reflect:!0,attribute:"sidebar-open"},chromeless:{type:Boolean,reflect:!0},_busy:{state:!0},_covered:{state:!0},_loadingText:{state:!0},_late:{state:!0}};static styles=Y`
    :host {
      display: flex;
      width: 100%;
      height: 100%;
    }
    #content {
      flex: 1;
      min-width: 0;
      position: relative;
      isolation: isolate;
    }
    #outlet {
      position: relative;
      height: 100%;
      overflow: auto;
      -webkit-overflow-scrolling: touch;
      overscroll-behavior: contain;
    }
    :host([narrow][sidebar-open]) #outlet {
      overflow: hidden;
    }
    #frame {
      position: absolute;
      inset: 0;
      overflow: hidden;
      background: var(--bino-bg);
    }
    #frame:not(.shown) {
      opacity: 0;
      pointer-events: none;
      transition: opacity var(--bino-transition-fast);
    }
    #frame > div {
      position: absolute;
      box-sizing: border-box;
      background: var(--bino-gray-100);
      border: 1px solid var(--bino-border);
    }
    #progress {
      position: absolute;
      top: 0;
      left: 0;
      right: 0;
      height: 3px;
      overflow: hidden;
      background: var(--bino-celeste-200);
    }
    #progress::before {
      content: '';
      display: block;
      width: 30%;
      height: 100%;
      background: var(--bino-primary);
      animation: progress 1.2s linear infinite;
    }
    @keyframes progress {
      from { transform: translateX(-100%); }
      to { transform: translateX(334%); }
    }
    @media (prefers-reduced-motion: reduce) {
      #progress::before {
        width: 100%;
        animation: none;
      }
    }
    #loading {
      position: absolute;
      left: 50%;
      bottom: calc(var(--bino-space-lg) + env(safe-area-inset-bottom, 0px));
      transform: translateX(-50%);
      display: flex;
      align-items: center;
      gap: var(--bino-space-md);
      box-sizing: border-box;
      width: max-content;
      max-width: calc(100% - 2 * var(--bino-space-md));
      font-size: var(--bino-font-size-md);
    }
    #loading.shown {
      padding: var(--bino-space-sm) var(--bino-space-md);
      border: 1px solid var(--bino-border);
      border-radius: var(--bino-radius);
      background: var(--bino-surface);
      box-shadow: var(--bino-shadow-dropdown);
    }
    #loading p {
      margin: 0;
      overflow-wrap: anywhere;
    }
    #loading button {
      flex-shrink: 0;
      min-height: 36px;
      padding: 0 var(--bino-space-md);
      border: 1px solid var(--bino-border);
      border-radius: var(--bino-radius);
      background: var(--bino-surface);
      color: var(--bino-text);
      font: inherit;
      cursor: pointer;
    }
    #loading button:hover {
      background: var(--bino-surface-hover);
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
      #frame,
      #progress,
      #loading,
      #sidebar-toggle,
      #scrim {
        display: none !important;
      }
    }
  `;constructor(){super(),this.narrow=!1,this.sidebarOpen=!0,this.chromeless=!1,this._busy=!1,this._covered=!1,this._emptyPage={},this._loadingText="",this._late=!1,this._timers=[],this._load=null,this._next=null}render(){return S`
      <bino-control-panel id="panel"></bino-control-panel>
      <div id="content">
        <div id="outlet" ?inert=${this._covered}><slot></slot></div>
        <div id="frame" class=${this._covered?"shown":""} aria-hidden="true"><div style=${et(this._emptyPage)}></div></div>
        ${this._busy?S`<div id="progress" aria-hidden="true"></div>`:""}
        <div id="loading" class=${this._loadingText?"shown":""}>
          <p role="status" aria-live="polite">${this._loadingText}${this._late?" This takes longer than usual.":""}</p>
          ${this._late?S`<button type="button" @click=${this._cancelLoad}>Cancel</button>`:""}
        </div>
      </div>
      <div id="scrim" @click=${this._closeSidebar}></div>
      <button id="sidebar-toggle" type="button"
        aria-controls="panel"
        aria-expanded=${this.sidebarOpen?"true":"false"}
        aria-label=${this.sidebarOpen?"Close sidebar":"Open sidebar"}
        @click=${this._toggleSidebar}>
        ${this.sidebarOpen?S`<svg width="20" height="20" viewBox="0 0 20 20" fill="none" aria-hidden="true">
              <path d="M5 5l10 10M15 5L5 15" stroke="currentColor" stroke-width="1.75" stroke-linecap="round"/>
            </svg>`:S`<svg width="20" height="20" viewBox="0 0 20 20" fill="none" aria-hidden="true">
              <path d="M3.5 5.5h13M3.5 10h13M3.5 14.5h13" stroke="currentColor" stroke-width="1.75" stroke-linecap="round"/>
            </svg>`}
      </button>
    `}firstUpdated(){this._controlPanel=this.renderRoot.querySelector("bino-control-panel"),this._outlet=this.renderRoot.getElementById("outlet"),this._fit=nt(this._outlet),this._pageIsShown(),this._syncChrome(),this._mq=window.matchMedia("(min-width: 1024px)"),this._mq.addEventListener("change",this._syncMode.bind(this)),this._syncMode(),document.addEventListener("keydown",this._onKeydown.bind(this)),this.addEventListener("bino-apply-params",this._onApplyParams.bind(this)),this.addEventListener("bino-navigate",this._onNavigate.bind(this)),this._initContent()}_pageIsShown(){this._shownURL=ge(),this._shownEntry=history.state,this._controlPanel.updateConfig({routes:re,queryParams:me,missingParams:te,invalidParams:K,currentPath:j,query:window.location.search,readAt:Re}),this._controlPanel.setLoading(!1)}_syncMode(){var e=this._mq.matches;this.narrow=!e,this.sidebarOpen=e,this._controlPanel&&(this._controlPanel.mode=e?"pinned":"drawer",this._controlPanel.open=this.sidebarOpen)}_syncChrome(){this.chromeless=Object.keys(re).length===0&&me.length===0}_toggleSidebar(){this.sidebarOpen=!this.sidebarOpen,this._controlPanel&&(this._controlPanel.open=this.sidebarOpen,this.narrow&&this.sidebarOpen&&this._controlPanel.focusFirst())}_closeSidebar(){if(this.sidebarOpen){this.sidebarOpen=!1,this._controlPanel&&(this._controlPanel.open=!1);var e=this.renderRoot.getElementById("sidebar-toggle");e&&e.focus()}}_onKeydown(e){e.key==="Escape"&&this.narrow&&this.sidebarOpen&&this._closeSidebar()}_initContent(){if(this._started=rt(),R.error){this._showPageError(R.error);return}if(te&&te.length>0){document.readyState==="loading"?document.addEventListener("DOMContentLoaded",this._showMissingParamsMessage.bind(this)):this._showMissingParamsMessage();return}this._started=this._started.then(this._injectInitialContent.bind(this))}_injectInitialContent(){if(ve){var e=Ce(ve),t=new DOMParser;it(e,t),ve=null,this._fit.rebind()}}_addBanner(e){var t=document.createElement("div");return t.className="bino-missing-params-banner",t.setAttribute("role","alert"),pe(S`
      <div class="bino-missing-icon">⚠</div>
      <div class="bino-missing-text">${e}</div>`,t),this.prepend(t),this._outlet.scrollTop=0,t}_removeBanners(){this.querySelectorAll(".bino-missing-params-banner").forEach(function(e){e.remove()})}_clearPage(){this.querySelectorAll("bn-context").forEach(function(e){e.remove()}),this._removeBanners()}_showMissingParamsMessage(){this._clearPage();var e=K.length===0?"Required parameters missing":K.length===1?"This value cannot be used":"These values cannot be used";this._addBanner(S`
      <strong>${e}</strong>
      ${K.map(function(t){var r=me.find(function(i){return i.name===t.name});return S`<p>${r.label||r.name}: "${t.value}" is not allowed. ${t.reason}</p>`})}
      ${te.length>K.length?S`<p>Please fill in the required fields marked with <span class="required">*</span> to view the report.</p>`:""}`)}_showPageError(e){this._clearPage(),this._addBanner(S`
      ${e.status===404?S`<strong>Page not found</strong><p>There is no page at this address. Choose a page in the menu.</p>`:S`<strong>This page could not be loaded</strong><p>Something went wrong on the server. Try again later.</p>`}
      <p>Error ID: ${e.id}. Please add it when you report this problem.</p>`)}_onApplyParams(e){this.narrow&&this._closeSidebar();var t=e.detail.params,r=j,i=t.toString();i&&(r+="?"+i),this._navigateTo(r)}_onNavigate(e){this.narrow&&this._closeSidebar();var t=e.detail.path;this._navigateTo(t)}_navigateTo(e){if(R.error){window.location.assign(e);return}this._loadContent(e,!0)}async _loadContent(e,t){this._load||(this._focused=Et()),this._stopLoad();var r=new AbortController;this._load={stop:r,isBack:!t};var i=be(e)===be(j);this._showTarget(e,i),this._startFeedback(e,i);try{var s=await this._fetchPage(e,r.signal,!0);if(r.signal.aborted)return;if(s.config.version!==R.version){this._loadWhole(e,t);return}if(s.report&&(await Pt(s.report,r.signal),await this._drawHidden(s.report,r.signal),r.signal.aborted))return}catch(l){if(r.signal.aborted)return;console.error("bino: navigation failed",l),this._cancelLoad(),this._showLoadError(l);return}te=s.config.missingParams||[],K=s.config.invalidParams||[],me=s.config.queryParams||[],j=s.config.currentPath||j,Re=s.config.readAt,s.report?this._swap(i&&t):this._showMissingParamsMessage(),t&&history.pushState(history.state+1,"",e),document.title=s.title,this._load=null,this._endFeedback(),this._pageIsShown(),this._syncChrome(),this._restoreFocus()}_loadWhole(e,t){var r=this;this._load.stop.signal.addEventListener("abort",function(){window.stop()}),window.addEventListener("pagehide",function(){r._load=null,r._giveUp()},{once:!0}),t?window.location.assign(e):window.location.reload()}async _fetchPage(e,t,r){var{response:i,text:s}=await lt(e,t),l=i.headers.get("Retry-After");if(r&&i.status===503&&l&&l<=30)return await ot(l*1e3),this._fetchPage(e,t,!1);if(i.status===429)throw ie("Too many requests.",l>0?"Try again in "+l+(l==="1"?" second.":" seconds."):"Try again later.");var m=new DOMParser,d=m.parseFromString(s,"text/html"),w=d.getElementById("bino-serve-config")?.textContent||"",g=w.match(/window\.__binoServeConfig\s*=\s*(\{[\s\S]*\})\s*;?\s*$/);if(!g)throw ie(i.ok?"The answer is no page of this report.":"The server answered with HTTP "+i.status+".");var v=JSON.parse(g[1]);if(v.error)throw v.error.status===404?ie("There is no page at this address.","Choose a page in the menu.",v.error.id):ie("Something went wrong on the server.","Try again later.",v.error.id);var p=m.parseFromString(Ce(v.initialContextBase64),"text/html").querySelector("bn-context");return{config:v,title:d.title,report:p}}_shownReport(){return this.querySelector("bn-context:not(.bino-next, .bino-old)")}async _drawHidden(e,t){if(await Promise.race([this._started,ot(2e3)]),!t.aborted){ve="";var r=this._shownReport();this._oldSeparator=r&&r.getAttribute("group-separator"),this._mustCover=!!r&&this._oldSeparator!==e.getAttribute("group-separator"),this._mustCover&&(this._covered=this._measurePage(),r.removeAttribute("group-separator")),e.classList.add("bino-next"),e.inert=!0,this._next=e,this._paper=document.createElement("style"),this._paper.textContent=Array.from(document.querySelectorAll("style[data-bn-page-size]"),function(i){return i.textContent}).pop()||"",e.append(this._paper),this.prepend(e),this._fit.rebind(),await ke(e,t)}}_swap(e){var t=this._next,r=this._shownReport(),i=this._outlet,s=e?i.scrollTop:0,l=r&&r.getBoundingClientRect().top;if(this._next=null,this._paper.remove(),this._removeBanners(),t.classList.remove("bino-next"),t.inert=!1,r&&this._covered)r.remove();else if(r){r.classList.add("bino-old"),r.inert=!0;var m=this._fit;setTimeout(function(){r.remove(),m.rebind()},200)}if(this._fit.rebind(),i.scrollTop=s,r){var d=l-i.getBoundingClientRect().top+i.scrollTop;r.style.top=d+"px",r.style.height=Math.max(0,Math.max(t.offsetHeight,i.clientHeight)-d)+"px"}}_showTarget(e,t){t?this._controlPanel.updateConfig({currentPath:j,query:new URL(e,window.location.origin).search,readAt:Re}):this._controlPanel.currentPath=Object.keys(re).find(function(r){return be(r)===be(e)}),this._controlPanel.setLoading(!0)}_startFeedback(e,t){var r=this,i=re[this._controlPanel.currentPath]||"the page";this._timers.forEach(clearTimeout),this._loadingText="",this._late=!1,this._mustCover=!1,this._timers=[setTimeout(function(){r._busy=!0,r._covered=(!t||r._mustCover)&&r._measurePage();var s=r._shownReport();s&&s.classList.toggle("bino-pale",!r._covered)},100),setTimeout(function(){r._loadingText="Loading "+i+"."},600),setTimeout(function(){r._late=!0},3e3)]}_endFeedback(){this._timers.forEach(clearTimeout),this._busy=!1,this._covered=!1,this._loadingText="",this._late=!1;var e=this._shownReport();e&&e.classList.remove("bino-pale")}_measurePage(){var e=Array.from(this.querySelectorAll("bn-context:not(.bino-next, .bino-old) > bn-layout-page"),function(i){return i.getBoundingClientRect()}),t=this._outlet.getBoundingClientRect(),r=e.find(function(i){return i.bottom>t.top});return r?(this._emptyPage={top:e[0].top-t.top+this._outlet.scrollTop+"px",left:r.left-t.left+"px",width:r.width+"px",height:r.height+"px"},!0):!1}_stopLoad(){if(this._load&&(this._load.stop.abort(),this._load=null,this._next)){this._next.remove(),this._next=null;var e=this._shownReport();if(e){this._oldSeparator&&e.setAttribute("group-separator",this._oldSeparator);var t=document.createComment("");e.append(t),t.remove()}this._fit.rebind()}}async _giveUp(){if(this._stopLoad(),this._endFeedback(),this._controlPanel.currentPath=j,this._controlPanel.query=new URL(this._shownURL,window.location.origin).search,this._controlPanel.setLoading(!1),this._mustCover){if(this._covered=this._measurePage(),await ke(this._shownReport()),this._load)return;this._covered=!1}this._restoreFocus()}async _restoreFocus(){await Promise.all([this.updateComplete,this._controlPanel.updateComplete]);var e=window.parent===window||document.hasFocus();e&&document.activeElement===document.body&&this._focused.focus({preventScroll:!0})}_cancelLoad(){if(this._giveUp(),this._shownURL!==ge()){var e=this._shownEntry-history.state;e?history.go(e):history.replaceState(history.state,"",this._shownURL)}}_onPopState(){if(this._shownURL!==ge()){this._loadContent(ge(),!1);return}history.state===null&&history.replaceState(this._shownEntry+1,""),this._shownEntry=history.state,this._load?.isBack&&this._giveUp()}_showLoadError(e){this._loadError&&this._loadError.remove(),this._loadError=this._addBanner(S`
      <strong>The page could not be loaded</strong>
      <p>${e.message} ${e.help||"Try again, or reload this page."}</p>
      ${e.id?S`<p>Error ID: ${e.id}. Please add it when you report this problem.</p>`:""}
      <p>The page below has not changed.</p>`)}};customElements.define("bino-serve-shell",Le);document.addEventListener("click",function(n){var e=n.target.closest("a[href]");if(e){var t=e.getAttribute("href");if(!(!t||t.startsWith("http")||t.startsWith("//")||t.startsWith("#"))){var r=new URL(t,window.location.origin),i=r.pathname;if(re.hasOwnProperty(i)){n.preventDefault();var s=document.querySelector("bino-serve-shell");s&&s._navigateTo(i+r.search)}}}});window.addEventListener("popstate",function(){var n=document.querySelector("bino-serve-shell");n&&n._onPopState()});R.error||history.replaceState(history.state||0,"",St+window.location.hash);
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

lit-html/directives/style-map.js:
  (**
   * @license
   * Copyright 2018 Google LLC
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
