var Ee=globalThis,Te=Ee.ShadowRoot&&(Ee.ShadyCSS===void 0||Ee.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,Ke=Symbol(),_t=new WeakMap,ce=class{constructor(e,t,i){if(this._$cssResult$=!0,i!==Ke)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(Te&&e===void 0){let i=t!==void 0&&t.length===1;i&&(e=_t.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),i&&_t.set(t,e))}return e}toString(){return this.cssText}},xt=r=>new ce(typeof r=="string"?r:r+"",void 0,Ke),C=(r,...e)=>{let t=r.length===1?r[0]:e.reduce((i,n,s)=>i+(o=>{if(o._$cssResult$===!0)return o.cssText;if(typeof o=="number")return o;throw Error("Value passed to 'css' function must be a 'css' function result: "+o+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(n)+r[s+1],r[0]);return new ce(t,r,Ke)},yt=(r,e)=>{if(Te)r.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let i=document.createElement("style"),n=Ee.litNonce;n!==void 0&&i.setAttribute("nonce",n),i.textContent=t.cssText,r.appendChild(i)}},Ge=Te?r=>r:r=>r instanceof CSSStyleSheet?(e=>{let t="";for(let i of e.cssRules)t+=i.cssText;return xt(t)})(r):r;var{is:ci,defineProperty:fi,getOwnPropertyDescriptor:mi,getOwnPropertyNames:gi,getOwnPropertySymbols:bi,getPrototypeOf:vi}=Object,Re=globalThis,wt=Re.trustedTypes,_i=wt?wt.emptyScript:"",xi=Re.reactiveElementPolyfillSupport,fe=(r,e)=>r,Ye={toAttribute(r,e){switch(e){case Boolean:r=r?_i:null;break;case Object:case Array:r=r==null?r:JSON.stringify(r)}return r},fromAttribute(r,e){let t=r;switch(e){case Boolean:t=r!==null;break;case Number:t=r===null?null:Number(r);break;case Object:case Array:try{t=JSON.parse(r)}catch{t=null}}return t}},At=(r,e)=>!ci(r,e),$t={attribute:!0,type:String,converter:Ye,reflect:!1,useDefault:!1,hasChanged:At};Symbol.metadata??=Symbol("metadata"),Re.litPropertyMetadata??=new WeakMap;var V=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=$t){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let i=Symbol(),n=this.getPropertyDescriptor(e,i,t);n!==void 0&&fi(this.prototype,e,n)}}static getPropertyDescriptor(e,t,i){let{get:n,set:s}=mi(this.prototype,e)??{get(){return this[t]},set(o){this[t]=o}};return{get:n,set(o){let d=n?.call(this);s?.call(this,o),this.requestUpdate(e,d,i)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??$t}static _$Ei(){if(this.hasOwnProperty(fe("elementProperties")))return;let e=vi(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(fe("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(fe("properties"))){let t=this.properties,i=[...gi(t),...bi(t)];for(let n of i)this.createProperty(n,t[n])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[i,n]of t)this.elementProperties.set(i,n)}this._$Eh=new Map;for(let[t,i]of this.elementProperties){let n=this._$Eu(t,i);n!==void 0&&this._$Eh.set(n,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let i=new Set(e.flat(1/0).reverse());for(let n of i)t.unshift(Ge(n))}else e!==void 0&&t.push(Ge(e));return t}static _$Eu(e,t){let i=t.attribute;return i===!1?void 0:typeof i=="string"?i:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let i of t.keys())this.hasOwnProperty(i)&&(e.set(i,this[i]),delete this[i]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return yt(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,i){this._$AK(e,i)}_$ET(e,t){let i=this.constructor.elementProperties.get(e),n=this.constructor._$Eu(e,i);if(n!==void 0&&i.reflect===!0){let s=(i.converter?.toAttribute!==void 0?i.converter:Ye).toAttribute(t,i.type);this._$Em=e,s==null?this.removeAttribute(n):this.setAttribute(n,s),this._$Em=null}}_$AK(e,t){let i=this.constructor,n=i._$Eh.get(e);if(n!==void 0&&this._$Em!==n){let s=i.getPropertyOptions(n),o=typeof s.converter=="function"?{fromAttribute:s.converter}:s.converter?.fromAttribute!==void 0?s.converter:Ye;this._$Em=n;let d=o.fromAttribute(t,s.type);this[n]=d??this._$Ej?.get(n)??d,this._$Em=null}}requestUpdate(e,t,i,n=!1,s){if(e!==void 0){let o=this.constructor;if(n===!1&&(s=this[e]),i??=o.getPropertyOptions(e),!((i.hasChanged??At)(s,t)||i.useDefault&&i.reflect&&s===this._$Ej?.get(e)&&!this.hasAttribute(o._$Eu(e,i))))return;this.C(e,t,i)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:i,reflect:n,wrapped:s},o){i&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,o??t??this[e]),s!==!0||o!==void 0)||(this._$AL.has(e)||(this.hasUpdated||i||(t=void 0),this._$AL.set(e,t)),n===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[n,s]of this._$Ep)this[n]=s;this._$Ep=void 0}let i=this.constructor.elementProperties;if(i.size>0)for(let[n,s]of i){let{wrapped:o}=s,d=this[n];o!==!0||this._$AL.has(n)||d===void 0||this.C(n,void 0,s,d)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(i=>i.hostUpdate?.()),this.update(t)):this._$EM()}catch(i){throw e=!1,this._$EM(),i}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};V.elementStyles=[],V.shadowRootOptions={mode:"open"},V[fe("elementProperties")]=new Map,V[fe("finalized")]=new Map,xi?.({ReactiveElement:V}),(Re.reactiveElementVersions??=[]).push("2.1.2");var Xe=globalThis,St=r=>r,Me=Xe.trustedTypes,kt=Me?Me.createPolicy("lit-html",{createHTML:r=>r}):void 0,Ze="$lit$",W=`lit$${Math.random().toFixed(9).slice(2)}$`,Je="?"+W,yi=`<${Je}>`,J=document,ge=()=>J.createComment(""),be=r=>r===null||typeof r!="object"&&typeof r!="function",et=Array.isArray,Ct=r=>et(r)||typeof r?.[Symbol.iterator]=="function",Qe=`[ 	
\f\r]`,me=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,Et=/-->/g,Tt=/>/g,X=RegExp(`>|${Qe}(?:([^\\s"'>=/]+)(${Qe}*=${Qe}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),Rt=/'/g,Mt=/"/g,Lt=/^(?:script|style|textarea|title)$/i,tt=r=>(e,...t)=>({_$litType$:r,strings:e,values:t}),p=tt(1),F=tt(2),Wi=tt(3),q=Symbol.for("lit-noChange"),S=Symbol.for("lit-nothing"),Pt=new WeakMap,Z=J.createTreeWalker(J,129);function Ot(r,e){if(!et(r)||!r.hasOwnProperty("raw"))throw Error("invalid template strings array");return kt!==void 0?kt.createHTML(e):e}var Bt=(r,e)=>{let t=r.length-1,i=[],n,s=e===2?"<svg>":e===3?"<math>":"",o=me;for(let d=0;d<t;d++){let l=r[d],b,f,_=-1,c=0;for(;c<l.length&&(o.lastIndex=c,f=o.exec(l),f!==null);)c=o.lastIndex,o===me?f[1]==="!--"?o=Et:f[1]!==void 0?o=Tt:f[2]!==void 0?(Lt.test(f[2])&&(n=RegExp("</"+f[2],"g")),o=X):f[3]!==void 0&&(o=X):o===X?f[0]===">"?(o=n??me,_=-1):f[1]===void 0?_=-2:(_=o.lastIndex-f[2].length,b=f[1],o=f[3]===void 0?X:f[3]==='"'?Mt:Rt):o===Mt||o===Rt?o=X:o===Et||o===Tt?o=me:(o=X,n=void 0);let k=o===X&&r[d+1].startsWith("/>")?" ":"";s+=o===me?l+yi:_>=0?(i.push(b),l.slice(0,_)+Ze+l.slice(_)+W+k):l+W+(_===-2?d:k)}return[Ot(r,s+(r[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),i]},ve=class r{constructor({strings:e,_$litType$:t},i){let n;this.parts=[];let s=0,o=0,d=e.length-1,l=this.parts,[b,f]=Bt(e,t);if(this.el=r.createElement(b,i),Z.currentNode=this.el.content,t===2||t===3){let _=this.el.content.firstChild;_.replaceWith(..._.childNodes)}for(;(n=Z.nextNode())!==null&&l.length<d;){if(n.nodeType===1){if(n.hasAttributes())for(let _ of n.getAttributeNames())if(_.endsWith(Ze)){let c=f[o++],k=n.getAttribute(_).split(W),$=/([.?@])?(.*)/.exec(c);l.push({type:1,index:s,name:$[2],strings:k,ctor:$[1]==="."?Ce:$[1]==="?"?Le:$[1]==="@"?Oe:te}),n.removeAttribute(_)}else _.startsWith(W)&&(l.push({type:6,index:s}),n.removeAttribute(_));if(Lt.test(n.tagName)){let _=n.textContent.split(W),c=_.length-1;if(c>0){n.textContent=Me?Me.emptyScript:"";for(let k=0;k<c;k++)n.append(_[k],ge()),Z.nextNode(),l.push({type:2,index:++s});n.append(_[c],ge())}}}else if(n.nodeType===8)if(n.data===Je)l.push({type:2,index:s});else{let _=-1;for(;(_=n.data.indexOf(W,_+1))!==-1;)l.push({type:7,index:s}),_+=W.length-1}s++}}static createElement(e,t){let i=J.createElement("template");return i.innerHTML=e,i}};function ee(r,e,t=r,i){if(e===q)return e;let n=i!==void 0?t._$Co?.[i]:t._$Cl,s=be(e)?void 0:e._$litDirective$;return n?.constructor!==s&&(n?._$AO?.(!1),s===void 0?n=void 0:(n=new s(r),n._$AT(r,t,i)),i!==void 0?(t._$Co??=[])[i]=n:t._$Cl=n),n!==void 0&&(e=ee(r,n._$AS(r,e.values),n,i)),e}var Pe=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:i}=this._$AD,n=(e?.creationScope??J).importNode(t,!0);Z.currentNode=n;let s=Z.nextNode(),o=0,d=0,l=i[0];for(;l!==void 0;){if(o===l.index){let b;l.type===2?b=new se(s,s.nextSibling,this,e):l.type===1?b=new l.ctor(s,l.name,l.strings,this,e):l.type===6&&(b=new Be(s,this,e)),this._$AV.push(b),l=i[++d]}o!==l?.index&&(s=Z.nextNode(),o++)}return Z.currentNode=J,n}p(e){let t=0;for(let i of this._$AV)i!==void 0&&(i.strings!==void 0?(i._$AI(e,i,t),t+=i.strings.length-2):i._$AI(e[t])),t++}},se=class r{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,i,n){this.type=2,this._$AH=S,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=i,this.options=n,this._$Cv=n?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=ee(this,e,t),be(e)?e===S||e==null||e===""?(this._$AH!==S&&this._$AR(),this._$AH=S):e!==this._$AH&&e!==q&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):Ct(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==S&&be(this._$AH)?this._$AA.nextSibling.data=e:this.T(J.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:i}=e,n=typeof i=="number"?this._$AC(e):(i.el===void 0&&(i.el=ve.createElement(Ot(i.h,i.h[0]),this.options)),i);if(this._$AH?._$AD===n)this._$AH.p(t);else{let s=new Pe(n,this),o=s.u(this.options);s.p(t),this.T(o),this._$AH=s}}_$AC(e){let t=Pt.get(e.strings);return t===void 0&&Pt.set(e.strings,t=new ve(e)),t}k(e){et(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,i,n=0;for(let s of e)n===t.length?t.push(i=new r(this.O(ge()),this.O(ge()),this,this.options)):i=t[n],i._$AI(s),n++;n<t.length&&(this._$AR(i&&i._$AB.nextSibling,n),t.length=n)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let i=St(e).nextSibling;St(e).remove(),e=i}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},te=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,i,n,s){this.type=1,this._$AH=S,this._$AN=void 0,this.element=e,this.name=t,this._$AM=n,this.options=s,i.length>2||i[0]!==""||i[1]!==""?(this._$AH=Array(i.length-1).fill(new String),this.strings=i):this._$AH=S}_$AI(e,t=this,i,n){let s=this.strings,o=!1;if(s===void 0)e=ee(this,e,t,0),o=!be(e)||e!==this._$AH&&e!==q,o&&(this._$AH=e);else{let d=e,l,b;for(e=s[0],l=0;l<s.length-1;l++)b=ee(this,d[i+l],t,l),b===q&&(b=this._$AH[l]),o||=!be(b)||b!==this._$AH[l],b===S?e=S:e!==S&&(e+=(b??"")+s[l+1]),this._$AH[l]=b}o&&!n&&this.j(e)}j(e){e===S?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},Ce=class extends te{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===S?void 0:e}},Le=class extends te{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==S)}},Oe=class extends te{constructor(e,t,i,n,s){super(e,t,i,n,s),this.type=5}_$AI(e,t=this){if((e=ee(this,e,t,0)??S)===q)return;let i=this._$AH,n=e===S&&i!==S||e.capture!==i.capture||e.once!==i.once||e.passive!==i.passive,s=e!==S&&(i===S||n);n&&this.element.removeEventListener(this.name,this,i),s&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},Be=class{constructor(e,t,i){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=i}get _$AU(){return this._$AM._$AU}_$AI(e){ee(this,e)}},qt={M:Ze,P:W,A:Je,C:1,L:Bt,R:Pe,D:Ct,V:ee,I:se,H:te,N:Le,U:Oe,B:Ce,F:Be},wi=Xe.litHtmlPolyfillSupport;wi?.(ve,se),(Xe.litHtmlVersions??=[]).push("3.3.2");var qe=(r,e,t)=>{let i=t?.renderBefore??e,n=i._$litPart$;if(n===void 0){let s=t?.renderBefore??null;i._$litPart$=n=new se(e.insertBefore(ge(),s),s,void 0,t??{})}return n._$AI(r),n};var it=globalThis,M=class extends V{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=qe(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return q}};M._$litElement$=!0,M.finalized=!0,it.litElementHydrateSupport?.({LitElement:M});var $i=it.litElementPolyfillSupport;$i?.({LitElement:M});(it.litElementVersions??=[]).push("4.2.2");var I={ATTRIBUTE:1,CHILD:2,PROPERTY:3,BOOLEAN_ATTRIBUTE:4,EVENT:5,ELEMENT:6},oe=r=>(...e)=>({_$litDirective$:r,values:e}),G=class{constructor(e){}get _$AU(){return this._$AM._$AU}_$AT(e,t,i){this._$Ct=e,this._$AM=t,this._$Ci=i}_$AS(e,t){return this.update(e,t)}update(e,t){return this.render(...t)}};var Ft="important",Ai=" !"+Ft,Fe=oe(class extends G{constructor(r){if(super(r),r.type!==I.ATTRIBUTE||r.name!=="style"||r.strings?.length>2)throw Error("The `styleMap` directive must be used in the `style` attribute and must be the only part in the attribute.")}render(r){return Object.keys(r).reduce((e,t)=>{let i=r[t];return i==null?e:e+`${t=t.includes("-")?t:t.replace(/(?:^(webkit|moz|ms|o)|)(?=[A-Z])/g,"-$&").toLowerCase()}:${i};`},"")}update(r,[e]){let{style:t}=r.element;if(this.ft===void 0)return this.ft=new Set(Object.keys(e)),this.render(e);for(let i of this.ft)e[i]==null&&(this.ft.delete(i),i.includes("-")?t.removeProperty(i):t[i]=null);for(let i in e){let n=e[i];if(n!=null){this.ft.add(i);let s=typeof n=="string"&&n.endsWith(Ai);i.includes("-")||s?t.setProperty(i,s?n.slice(0,-11):n,s?Ft:""):t[i]=n}}return q}});var Si=(function(){"use strict";let r=()=>{},e={morphStyle:"outerHTML",callbacks:{beforeNodeAdded:r,afterNodeAdded:r,beforeNodeMorphed:r,afterNodeMorphed:r,beforeNodeRemoved:r,afterNodeRemoved:r,beforeAttributeUpdated:r},head:{style:"merge",shouldPreserve:c=>c.getAttribute("im-preserve")==="true",shouldReAppend:c=>c.getAttribute("im-re-append")==="true",shouldRemove:r,afterHeadMorphed:r},restoreFocus:!0};function t(c,k,$={}){c=f(c);let E=_(k),R=b(c,E,$),A=n(R,()=>d(R,c,E,u=>u.morphStyle==="innerHTML"?(s(u,c,E),Array.from(c.childNodes)):i(u,c,E)));return R.pantry.remove(),A}function i(c,k,$){let E=_(k);return s(c,E,$,k,k.nextSibling),Array.from(E.childNodes)}function n(c,k){if(!c.config.restoreFocus)return k();let $=document.activeElement;if(!($ instanceof HTMLInputElement||$ instanceof HTMLTextAreaElement))return k();let{id:E,selectionStart:R,selectionEnd:A}=$,u=k();return E&&E!==document.activeElement?.getAttribute("id")&&($=c.target.querySelector(`[id="${E}"]`),$?.focus()),$&&!$.selectionEnd&&A&&$.setSelectionRange(R,A),u}let s=(function(){function c(a,h,g,m=null,x=null){h instanceof HTMLTemplateElement&&g instanceof HTMLTemplateElement&&(h=h.content,g=g.content),m||=h.firstChild;for(let w of g.childNodes){if(m&&m!=x){let P=$(a,w,m,x);if(P){P!==m&&R(a,m,P),o(P,w,a),m=P.nextSibling;continue}}if(w instanceof Element){let P=w.getAttribute("id");if(a.persistentIds.has(P)){let j=A(h,P,m,a);o(j,w,a),m=j.nextSibling;continue}}let T=k(h,w,m,a);T&&(m=T.nextSibling)}for(;m&&m!=x;){let w=m;m=m.nextSibling,E(a,w)}}function k(a,h,g,m){if(m.callbacks.beforeNodeAdded(h)===!1)return null;if(m.idMap.has(h)){let x=document.createElement(h.tagName);return a.insertBefore(x,g),o(x,h,m),m.callbacks.afterNodeAdded(x),x}else{let x=document.importNode(h,!0);return a.insertBefore(x,g),m.callbacks.afterNodeAdded(x),x}}let $=(function(){function a(m,x,w,T){let P=null,j=x.nextSibling,vt=0,H=w;for(;H&&H!=T;){if(g(H,x)){if(h(m,H,x))return H;P===null&&(m.idMap.has(H)||(P=H))}if(P===null&&j&&g(H,j)&&(vt++,j=j.nextSibling,vt>=2&&(P=void 0)),m.activeElementAndParents.includes(H))break;H=H.nextSibling}return P||null}function h(m,x,w){let T=m.idMap.get(x),P=m.idMap.get(w);if(!P||!T)return!1;for(let j of T)if(P.has(j))return!0;return!1}function g(m,x){let w=m,T=x;return w.nodeType===T.nodeType&&w.tagName===T.tagName&&(!w.getAttribute?.("id")||w.getAttribute?.("id")===T.getAttribute?.("id"))}return a})();function E(a,h){if(a.idMap.has(h))v(a.pantry,h,null);else{if(a.callbacks.beforeNodeRemoved(h)===!1)return;h.parentNode?.removeChild(h),a.callbacks.afterNodeRemoved(h)}}function R(a,h,g){let m=h;for(;m&&m!==g;){let x=m;m=m.nextSibling,E(a,x)}return m}function A(a,h,g,m){let x=m.target.getAttribute?.("id")===h&&m.target||m.target.querySelector(`[id="${h}"]`)||m.pantry.querySelector(`[id="${h}"]`);return u(x,m),v(a,x,g),x}function u(a,h){let g=a.getAttribute("id");for(;a=a.parentNode;){let m=h.idMap.get(a);m&&(m.delete(g),m.size||h.idMap.delete(a))}}function v(a,h,g){if(a.moveBefore)try{a.moveBefore(h,g)}catch{a.insertBefore(h,g)}else a.insertBefore(h,g)}return c})(),o=(function(){function c(u,v,a){return a.ignoreActive&&u===document.activeElement?null:(a.callbacks.beforeNodeMorphed(u,v)===!1||(u instanceof HTMLHeadElement&&a.head.ignore||(u instanceof HTMLHeadElement&&a.head.style!=="morph"?l(u,v,a):(k(u,v,a),A(u,a)||s(a,u,v))),a.callbacks.afterNodeMorphed(u,v)),u)}function k(u,v,a){let h=v.nodeType;if(h===1){let g=u,m=v,x=g.attributes,w=m.attributes;for(let T of w)R(T.name,g,"update",a)||g.getAttribute(T.name)!==T.value&&g.setAttribute(T.name,T.value);for(let T=x.length-1;0<=T;T--){let P=x[T];if(P&&!m.hasAttribute(P.name)){if(R(P.name,g,"remove",a))continue;g.removeAttribute(P.name)}}A(g,a)||$(g,m,a)}(h===8||h===3)&&u.nodeValue!==v.nodeValue&&(u.nodeValue=v.nodeValue)}function $(u,v,a){if(u instanceof HTMLInputElement&&v instanceof HTMLInputElement&&v.type!=="file"){let h=v.value,g=u.value;E(u,v,"checked",a),E(u,v,"disabled",a),v.hasAttribute("value")?g!==h&&(R("value",u,"update",a)||(u.setAttribute("value",h),u.value=h)):R("value",u,"remove",a)||(u.value="",u.removeAttribute("value"))}else if(u instanceof HTMLOptionElement&&v instanceof HTMLOptionElement)E(u,v,"selected",a);else if(u instanceof HTMLTextAreaElement&&v instanceof HTMLTextAreaElement){let h=v.value,g=u.value;if(R("value",u,"update",a))return;h!==g&&(u.value=h),u.firstChild&&u.firstChild.nodeValue!==h&&(u.firstChild.nodeValue=h)}}function E(u,v,a,h){let g=v[a],m=u[a];if(g!==m){let x=R(a,u,"update",h);x||(u[a]=v[a]),g?x||u.setAttribute(a,""):R(a,u,"remove",h)||u.removeAttribute(a)}}function R(u,v,a,h){return u==="value"&&h.ignoreActiveValue&&v===document.activeElement?!0:h.callbacks.beforeAttributeUpdated(u,v,a)===!1}function A(u,v){return!!v.ignoreActiveValue&&u===document.activeElement&&u!==document.body}return c})();function d(c,k,$,E){if(c.head.block){let R=k.querySelector("head"),A=$.querySelector("head");if(R&&A){let u=l(R,A,c);return Promise.all(u).then(()=>{let v=Object.assign(c,{head:{block:!1,ignore:!0}});return E(v)})}}return E(c)}function l(c,k,$){let E=[],R=[],A=[],u=[],v=new Map;for(let h of k.children)v.set(h.outerHTML,h);for(let h of c.children){let g=v.has(h.outerHTML),m=$.head.shouldReAppend(h),x=$.head.shouldPreserve(h);g||x?m?R.push(h):(v.delete(h.outerHTML),A.push(h)):$.head.style==="append"?m&&(R.push(h),u.push(h)):$.head.shouldRemove(h)!==!1&&R.push(h)}u.push(...v.values());let a=[];for(let h of u){let g=document.createRange().createContextualFragment(h.outerHTML).firstChild;if($.callbacks.beforeNodeAdded(g)!==!1){if("href"in g&&g.href||"src"in g&&g.src){let m,x=new Promise(function(w){m=w});g.addEventListener("load",function(){m()}),a.push(x)}c.appendChild(g),$.callbacks.afterNodeAdded(g),E.push(g)}}for(let h of R)$.callbacks.beforeNodeRemoved(h)!==!1&&(c.removeChild(h),$.callbacks.afterNodeRemoved(h));return $.head.afterHeadMorphed(c,{added:E,kept:A,removed:R}),a}let b=(function(){function c(a,h,g){let{persistentIds:m,idMap:x}=u(a,h),w=k(g),T=w.morphStyle||"outerHTML";if(!["innerHTML","outerHTML"].includes(T))throw`Do not understand how to morph style ${T}`;return{target:a,newContent:h,config:w,morphStyle:T,ignoreActive:w.ignoreActive,ignoreActiveValue:w.ignoreActiveValue,restoreFocus:w.restoreFocus,idMap:x,persistentIds:m,pantry:$(),activeElementAndParents:E(a),callbacks:w.callbacks,head:w.head}}function k(a){let h=Object.assign({},e);return Object.assign(h,a),h.callbacks=Object.assign({},e.callbacks,a.callbacks),h.head=Object.assign({},e.head,a.head),h}function $(){let a=document.createElement("div");return a.hidden=!0,document.body.insertAdjacentElement("afterend",a),a}function E(a){let h=[],g=document.activeElement;if(g?.tagName!=="BODY"&&a.contains(g))for(;g&&(h.push(g),g!==a);)g=g.parentElement;return h}function R(a){let h=Array.from(a.querySelectorAll("[id]"));return a.getAttribute?.("id")&&h.push(a),h}function A(a,h,g,m){for(let x of m){let w=x.getAttribute("id");if(h.has(w)){let T=x;for(;T;){let P=a.get(T);if(P==null&&(P=new Set,a.set(T,P)),P.add(w),T===g)break;T=T.parentElement}}}}function u(a,h){let g=R(a),m=R(h),x=v(g,m),w=new Map;A(w,x,a,g);let T=h.__idiomorphRoot||h;return A(w,x,T,m),{persistentIds:x,idMap:w}}function v(a,h){let g=new Set,m=new Map;for(let{id:w,tagName:T}of a)m.has(w)?g.add(w):m.set(w,T);let x=new Set;for(let{id:w,tagName:T}of h)x.has(w)?g.add(w):m.get(w)===T&&x.add(w);for(let w of g)x.delete(w);return x}return c})(),{normalizeElement:f,normalizeParent:_}=(function(){let c=new WeakSet;function k(A){return A instanceof Document?A.documentElement:A}function $(A){if(A==null)return document.createElement("div");if(typeof A=="string")return $(R(A));if(c.has(A))return A;if(A instanceof Node){if(A.parentNode)return new E(A);{let u=document.createElement("div");return u.append(A),u}}else{let u=document.createElement("div");for(let v of[...A])u.append(v);return u}}class E{constructor(u){this.originalNode=u,this.realParentNode=u.parentNode,this.previousSibling=u.previousSibling,this.nextSibling=u.nextSibling}get childNodes(){let u=[],v=this.previousSibling?this.previousSibling.nextSibling:this.realParentNode.firstChild;for(;v&&v!=this.nextSibling;)u.push(v),v=v.nextSibling;return u}querySelectorAll(u){return this.childNodes.reduce((v,a)=>{if(a instanceof Element){a.matches(u)&&v.push(a);let h=a.querySelectorAll(u);for(let g=0;g<h.length;g++)v.push(h[g])}return v},[])}insertBefore(u,v){return this.realParentNode.insertBefore(u,v)}moveBefore(u,v){return this.realParentNode.moveBefore(u,v)}get __idiomorphRoot(){return this.originalNode}}function R(A){let u=new DOMParser,v=A.replace(/<svg(\s[^>]*>|>)([\s\S]*?)<\/svg>/gim,"");if(v.match(/<\/html>/)||v.match(/<\/head>/)||v.match(/<\/body>/)){let a=u.parseFromString(A,"text/html");if(v.match(/<\/html>/))return c.add(a),a;{let h=a.firstChild;return h&&c.add(h),h}}else{let h=u.parseFromString("<body><template>"+A+"</template></body>","text/html").body.querySelector("template").content;return c.add(h),h}}return{normalizeElement:k,normalizeParent:$}})();return{morph:t,defaults:e}})();function Ut(r){if(!r)return"";try{return new TextDecoder("utf-8").decode(Uint8Array.from(atob(r),function(e){return e.charCodeAt(0)}))}catch(e){return console.error("bino: decode failed",e),""}}function Nt(){return customElements.get("bn-context")?Promise.resolve():customElements.whenDefined("bn-context")}function Ht(r){var e=!1,t=0;function i(){e||(e=!0,setTimeout(function(){e=!1,n().length&&(clearTimeout(t),t=setTimeout(function(){document.querySelectorAll("bn-context").forEach(s)},150))},0))}function n(){return Array.from(document.querySelectorAll("bn-context")).filter(o)}function s(f){f.style.textRendering="geometricPrecision",f.offsetWidth,f.style.textRendering=""}function o(f){var _=getComputedStyle(f),c=f.clientWidth-parseFloat(_.paddingLeft)-parseFloat(_.paddingRight);if(c<=0)return!1;var k=f.classList.contains("bino-paged"),$=f.clientHeight-parseFloat(_.paddingTop)-parseFloat(_.paddingBottom),E=f.querySelectorAll(":scope > bn-layout-page"),R=!1,A=!1;return E.forEach(function(u){var v=u.offsetWidth,a=u.offsetHeight;if(!(v<=0)){var h=Math.min(1,c/v,k?$/a:1),g=u.style.getPropertyValue("--bino-fit-scale");R||=g!==String(h),A||=!g,u.style.setProperty("--bino-fit-scale",String(h)),u.style.setProperty("--bino-fit-w",v+"px"),u.style.setProperty("--bino-fit-h",a+"px");var m=Math.min(E[0].offsetWidth/v,E[0].offsetHeight/a);u.style.setProperty("--bino-print-zoom",String(m<1?m*.99:1))}}),A&&s(f),R}var d=new ResizeObserver(i);d.observe(r);var l=new ResizeObserver(i);function b(){l.disconnect(),document.querySelectorAll("bn-context > bn-layout-page, bn-context.bino-paged").forEach(function(f){l.observe(f)}),n().forEach(s)}return{rebind:b,schedule:i}}function Ue(){for(var r=document.activeElement;r?.shadowRoot?.activeElement;)r=r.shadowRoot.activeElement;return r}function ae(){return window.parent===window||document.hasFocus()}function rt(r){for(var e of r.querySelectorAll("*")){if(e.matches("a[href], button, input")&&e.tabIndex>=0)return e;var t=e.shadowRoot&&rt(e.shadowRoot);if(t)return t}return null}function ie(r,e){return new Promise(function(t){var i=jt(r);function n(){var{quiet:s,time:o}=i(),d=r.querySelector("bn-layout-page");s>=60&&(!d||d.offsetWidth>0)||o>=2e3||e?.aborted?t():setTimeout(n,16)}n()})}function Dt(r,e){return new Promise(function(t){var i=jt(r),n=0;function s(){var{quiet:o,time:d,loads:l,hasEmpty:b}=i();(l||b&&d<1e4||ki(r.parentElement))&&(n=d);var f=d-n;e.aborted||r.offsetWidth>0&&(Math.min(o,f)>=120||f>=2e3)?t():setTimeout(function(){requestAnimationFrame(s)},d<2e3?0:250)}s()})}function zt(){window.componentRegisterIsRenderedResult=!1,window.componentRegisterFailures=[]}function ki(r){return!!r?.querySelector("bn-dataset[src], bn-datasource[src]")&&!window.componentRegisterIsRenderedResult&&!window.componentRegisterFailures?.length}function jt(r){var e=performance.now(),t=e,i=[];return function(){var n=performance.now(),{geometry:s,loads:o,hasEmpty:d}=Ei(r);return(o||s.length!==i.length||s.some(function(l,b){return l!==i[b]}))&&(i=s,t=n),{quiet:n-t,time:n-e,loads:o,hasEmpty:d}}}function Ei(r){var e=r.getBoundingClientRect(),t=[],i=document.fonts.status==="loading",n=!1;function s(o){o.querySelectorAll("*").forEach(function(d){var l=d.getBoundingClientRect();t.push(Math.round((l.x-e.x)*100),Math.round((l.y-e.y)*100),Math.round(l.width*100),Math.round(l.height*100)),(d.complete===!1||d.componentOnReady&&!d.classList.contains("hydrated"))&&(i=!0),Ti(d)&&!It(d)&&!It(d.shadowRoot)&&(n=!0),d.shadowRoot&&s(d.shadowRoot)})}return s(r),r.shadowRoot&&s(r.shadowRoot),{geometry:t,loads:i,hasEmpty:n}}function Ti(r){return r.localName.includes("-")&&!/^(bn|bino)-/.test(r.localName)}function It(r){return Array.from(r?.childNodes||[]).some(function(e){return e.localName?!/^(style|script|slot)$/.test(e.localName):e.nodeType===Node.TEXT_NODE&&!!e.data.trim()})}function _e(r){return r?"#page="+(r+1):""}var Ne=class{constructor(e,t){this.report=e,this.paged=!1,this.at=0,this._pages=Array.from(e.querySelectorAll(":scope > bn-layout-page")),this._contents=new Map,this._isMarked=!1,this._onDrawn=t,zt()}get count(){return this._pages.length}get waiting(){return this._pages.filter(Vt).length}pageOf(e){var t=/^#page=(\d+)$/.exec(e);if(t)return Math.max(0,Math.min(Number(t[1]),this.count)-1);var i=Ri(e),n=i?this._pages.findIndex(s=>Wt(s,i)||Wt(this._contents.get(s),i)):0;return Math.max(0,n)}mostIn(e){var t=this._pages.map(function(i){var n=i.getBoundingClientRect();return Math.min(n.bottom,e.bottom)-Math.max(n.top,e.top)});return t.indexOf(Math.max(...t))}element(e){return this._pages[e]}setPaged(e){this.paged=e&&this.count>1,this.paged&&!this._isMarked&&(this._isMarked=!0,this._pages.forEach(t=>{if(t.classList.add("bino-waits"),this.report.ownerDocument!==document){var i=document.createDocumentFragment();i.append(...t.childNodes),this._contents.set(t,i)}})),this.report.classList.toggle("bino-paged",this.paged),delete this.report.dataset.turned,this.paged?this.show(this.at):this._pages.forEach(this._fill,this)}show(e){e!==this.at&&(this.report.dataset.turned=e>this.at?"on":"back"),this.at=e,this._pages.forEach(function(t,i){t.classList.toggle("bino-current",i===e)}),this._fill(this._pages[e])}async drawRest(){this.stop();for(var e=this._stop=new AbortController,t=this._pages.filter(Vt);t.length&&!e.signal.aborted;){var i=t.reduce((s,o)=>this._distance(o)<this._distance(s)?o:s);t.splice(t.indexOf(i),1);var n=this._fill(i)||i===this._pages[this.at];this._waitFor(i,e.signal),n&&await ie(i,e.signal)}}stop(){this._stop?.abort()}async _waitFor(e,t){await Dt(e,t),!t.aborted&&(e.classList.remove("bino-waits"),this._onDrawn())}_distance(e){var t=this._pages.indexOf(e)-this.at;return t<0?-t+.5:t}_fill(e){var t=this._contents.get(e);return t?(this._contents.delete(e),e.append(t),!0):!1}};function Vt(r){return r.classList.contains("bino-waits")}function Ri(r){try{return decodeURIComponent(r.slice(1))}catch{return""}}function Wt(r,e){if(!r)return!1;var t='[id="'+CSS.escape(e)+'"]';return!!r.querySelector(t)||Array.from(r.querySelectorAll("bn-text[value]")).some(function(i){var n=document.createElement("template");return n.innerHTML=i.getAttribute("value"),!!n.content.querySelector(t)})}function z(r){return r.type==="number_range"?[r.name,r.name+"_max"]:[r.name]}function K(r,e){var t=new URLSearchParams(r),i=new URLSearchParams;return e.forEach(function(n){t.getAll(n).forEach(function(s){i.append(n,s)})}),i.toString()}function xe(r,e,t){var i=new URLSearchParams(e);return Object.entries(t).forEach(function([n,s]){i.delete(n),(s||[]).forEach(function(o){i.append(n,o)})}),K(i,r)}function Gt(r){return(r.multiple?r.defaults||[]:[r.default??""]).filter(Boolean)}function re(r,e){var t=new URLSearchParams(e).getAll(r.name);r.multiple||(t=t.slice(0,1));var i=t.filter(Boolean);return!i.length&&!(t.length&&r.allowEmpty)&&(i=Gt(r)),[...new Set(i)]}function le(r,e){return new URLSearchParams(e).get(r.name+"_max")||""}function He(r,e){return r.required&&!re(r,e).length}function ye(r){return r.type==="number_range"&&r.options?.min!==void 0&&r.options?.max!==void 0}function Ie(r,e,t){var{min:i,max:n}=r.options,s=function(o,d){var l=parseFloat(o);return isNaN(l)?d:Math.min(Math.max(l,i),n)};return[s(e,i),s(t,n)]}function De(r,e,t){var i=(r.options?.items||[]).filter(function(s){return s.value||!r.multiple}),n=e.filter(function(s){return!i.some(function(o){return o.value===s})});return n.map(function(s){return{value:s,label:s+(r.optionsFailed?"":" ("+t.notListed+")")}}).concat(i.map(function(s){return{value:s.value,label:s.label||s.value}}))}function we(r){return r.label||r.name}function Y(r,e,t,i){var n=[e[0]||"",t];if(ye(r)&&(n=Ie(r,...n).map(String)),r.type==="number_range"){var[s,o]=n.map(i.number);return!s&&!o?i.empty:o?s?s+" "+i.to+" "+o:i.to+" "+o:i.from+" "+s}if(r.type==="select"){var d=De(r,e,i);return e.length?e.map(function(b){return d.find(function(f){return f.value===b}).label}).join(", "):d.find(function(b){return!b.value})?.label||i.none}if(!e.length)return i.empty;if(r.type==="number")return i.number(e[0]);var l=r.type==="date"?new Date(e[0]+"T00:00"):r.type==="date_time"?new Date(e[0]):NaN;return isNaN(l)||new Date(e[0].slice(0,10)).getUTCDate()!==Number(e[0].slice(8,10))?e[0]:l.toLocaleString(i.locale,r.type==="date"?{dateStyle:"medium"}:{dateStyle:"medium",timeStyle:"short"})}function Mi(r,e){var[t,i]=[e,""].map(function(n){var s=re(r,n);if(r.type!=="number_range")return s.sort();var o=[s[0]||"",le(r,n)];return ye(r)?Ie(r,...o):o});return t.join(`
`)===i.join(`
`)}var Kt=3;function Yt(r,e,t,i){return r.filter(function(n){return!t[n.name]&&!Mi(n,e)}).flatMap(function(n){var s=re(n,e),o=we(n)+": ",d=Object.fromEntries(z(n).map(function(f){return[f,null]})),l=!n.required;if(n.type!=="select"||!s.length||s.length>Kt){var b=o+(s.length>Kt?i.chosen(s.length):Y(n,s,le(n,e),i));return[{param:n.name,text:b,name:b,changes:l?d:null}]}return n.multiple&&n.allowEmpty&&Gt(n).length&&(d={[n.name]:[""]}),s.map(function(f){var _=Y(n,[f],"",i),c=s.filter(function(k){return k!==f});return{param:n.name,text:_,name:o+_,changes:c.length?{[n.name]:c}:l?d:null}})})}function Qt(r,e){var t=r.filter(function(i){return!i.required&&!e[i.name]}).flatMap(z);return Object.fromEntries(t.map(function(i){return[i,null]}))}function U(r){return F`<svg class="icon" viewBox="0 0 24 24" aria-hidden="true">${r}</svg>`}var L={sidebar:U(F`<rect x="3.5" y="4.5" width="17" height="15" rx="1.5"/><path d="M9 4.5v15"/>`),menu:U(F`<path d="M4 6.5h16M4 12h16M4 17.5h16"/>`),close:U(F`<path d="M6 6l12 12M18 6L6 18"/>`),filter:U(F`<path d="M4 5h16l-6.2 7.4V19l-3.6-2v-4.6z"/>`),lock:U(F`<rect x="5.5" y="10.5" width="13" height="9" rx="1.5"/><path d="M8.5 10.5V8a3.5 3.5 0 0 1 7 0v2.5"/>`),down:U(F`<path d="M6 9.5l6 6 6-6"/>`),check:U(F`<path d="M5 12.5l4.5 4.5L19 7.5"/>`),less:U(F`<path d="M5.5 12h13"/>`),previous:U(F`<path d="M14.5 5l-7 7 7 7"/>`),next:U(F`<path d="M9.5 5l7 7-7 7"/>`),fluent:U(F`<path d="M5 4h14v6H5zM5 14h14v6H5z"/>`),paged:U(F`<path d="M5 4h14v16H5z"/>`),more:U(F`<path d="M5.5 12h13M12 5.5v13"/>`)};var Pi={locale:"en-GB",number:function(r){return r},sidebar:"Menu and filters",fold:"Fold the sidebar",unfold:"Open the sidebar",openSheet:"Open menu and filters",close:"Close",menu:"Pages",morePages:"More",filters:"Filters",openFilters:function(r){return"Open the filters"+(r?", "+r+" active":"")},readAt:"Data read on",chosen:function(r){return r+" chosen"},none:"No selection",empty:"empty",choose:"Please choose",notListed:"not in the list",optionsFailed:"Options could not be loaded.",badValue:"Enter a valid value.",chooseValue:"Choose a value.",chooseRange:"Choose a range.",fullRange:"Use the full range",required:"required",locked:"cannot be changed here",search:"Search",nothingFound:"Nothing found",from:"from",to:"to",minimum:"minimum",maximum:"maximum",less:"less",more:"more",activeFilters:"Active filters",remove:function(r){return"Remove "+r},reset:"Reset",resetAll:"Reset all filters",view:"View",views:{fluent:{name:"Fluent",label:"Fluent, all pages below each other"},paged:{name:"Pages",label:"Pages, one at a time"}},previousPage:"Previous page",nextPage:"Next page",pageOf:function(r,e){return"Page "+r+" of "+e},notPrinted:function(r,e){return r+" of "+e+(r===1?" pages is missing here. It was":" pages are missing here. They were")+" not drawn yet. Print again in a moment."},loading:function(r){return"Loading "+(r||"the page")+"."},late:"This takes longer than usual.",cancel:"Cancel",missingTitle:"Required parameters missing",refusedTitle:function(r){return r===1?"This value cannot be used":"These values cannot be used"},refused:function(r,e){return r+': "'+e+'" is not allowed.'},fillIn:["Please fill in the required fields marked with","to view the report."],notFoundTitle:"Page not found",notFound:"There is no page at this address.",chooseInMenu:"Choose a page in the menu.",failedTitle:"This page could not be loaded",failed:"Something went wrong on the server.",tryLater:"Try again later.",errorID:function(r){return"Error ID: "+r+". Please add it when you report this problem."},loadFailedTitle:"The page could not be loaded",notChanged:"The page below has not changed.",tryAgain:"Try again, or reload this page.",noAnswer:"The server did not answer.",tooMany:"Too many requests.",tryIn:function(r){return"Try again in "+r+(r==="1"?" second.":" seconds.")},noReportPage:"The answer is no page of this report.",status:function(r){return"The server answered with HTTP "+r+"."}},Ci={locale:"de-DE",number:function(r){return r.replace(".",",")},sidebar:"Men\xFC und Filter",fold:"Seitenleiste einklappen",unfold:"Seitenleiste \xF6ffnen",openSheet:"Men\xFC und Filter \xF6ffnen",close:"Schlie\xDFen",menu:"Seiten",morePages:"Mehr",filters:"Filter",openFilters:function(r){return"Filter \xF6ffnen"+(r?", "+r+" aktiv":"")},readAt:"Daten gelesen am",chosen:function(r){return r+" gew\xE4hlt"},none:"Keine Auswahl",empty:"leer",choose:"Bitte w\xE4hlen",notListed:"nicht in der Liste",optionsFailed:"Die Optionen konnten nicht geladen werden.",badValue:"Bitte einen g\xFCltigen Wert eingeben.",chooseValue:"Bitte einen Wert w\xE4hlen.",chooseRange:"Bitte einen Bereich w\xE4hlen.",fullRange:"Ganzen Bereich \xFCbernehmen",required:"Pflichtfeld",locked:"hier nicht \xE4nderbar",search:"Suchen",nothingFound:"Nichts gefunden",from:"ab",to:"bis",minimum:"Minimum",maximum:"Maximum",less:"weniger",more:"mehr",activeFilters:"Aktive Filter",remove:function(r){return r+" entfernen"},reset:"Zur\xFCcksetzen",resetAll:"Alle Filter zur\xFCcksetzen",view:"Ansicht",views:{fluent:{name:"Flie\xDFend",label:"Flie\xDFend, alle Seiten untereinander"},paged:{name:"Seiten",label:"Seiten, eine nach der anderen"}},previousPage:"Vorige Seite",nextPage:"N\xE4chste Seite",pageOf:function(r,e){return"Seite "+r+" von "+e},notPrinted:function(r,e){return r+" von "+e+(r===1?" Seiten fehlt hier. Sie war":" Seiten fehlen hier. Sie waren")+" noch nicht gezeichnet. Bitte gleich noch einmal drucken."},loading:function(r){return"L\xE4dt "+(r||"die Seite")+"."},late:"Das dauert l\xE4nger als sonst.",cancel:"Abbrechen",missingTitle:"Es fehlen Angaben",refusedTitle:function(r){return r===1?"Dieser Wert ist nicht m\xF6glich":"Diese Werte sind nicht m\xF6glich"},refused:function(r,e){return r+": \u201E"+e+"\u201C ist nicht erlaubt."},fillIn:["Bitte die Felder mit","ausf\xFCllen, um den Bericht zu sehen."],notFoundTitle:"Seite nicht gefunden",notFound:"Unter dieser Adresse gibt es keine Seite.",chooseInMenu:"Bitte eine Seite im Men\xFC w\xE4hlen.",failedTitle:"Diese Seite konnte nicht geladen werden",failed:"Auf dem Server ist ein Fehler aufgetreten.",tryLater:"Bitte sp\xE4ter noch einmal versuchen.",errorID:function(r){return"Fehler-ID: "+r+". Bitte bei einer Meldung mit angeben."},loadFailedTitle:"Die Seite konnte nicht geladen werden",notChanged:"Die Seite darunter ist unver\xE4ndert.",tryAgain:"Bitte noch einmal versuchen oder diese Seite neu laden.",noAnswer:"Der Server hat nicht geantwortet.",tooMany:"Zu viele Anfragen.",tryIn:function(r){return"Bitte in "+r+(r==="1"?" Sekunde":" Sekunden")+" noch einmal versuchen."},noReportPage:"Die Antwort ist keine Seite dieses Berichts.",status:function(r){return"Der Server hat mit HTTP "+r+" geantwortet."}};function nt(r){return r==="de"?Ci:Pi}var B=C`
  *, *::before, *::after {
    box-sizing: border-box;
  }
  [hidden] {
    display: none !important;
  }
  button, input {
    font: inherit;
    color: inherit;
  }
  button {
    padding: 0;
    border: 0;
    background: none;
    cursor: pointer;
    -webkit-tap-highlight-color: transparent;
  }
  button[aria-disabled="true"] {
    opacity: 0.4;
    cursor: default;
  }
  :focus-visible {
    outline: 2px solid var(--bino-shell-focus);
    outline-offset: 2px;
  }
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .icon {
    display: block;
    flex: none;
    width: 18px;
    height: 18px;
    fill: none;
    stroke: currentColor;
    stroke-width: 1.7;
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  .icon-button {
    display: grid;
    place-items: center;
    flex: none;
    width: 38px;
    height: 38px;
    border-radius: 9px;
  }
  .icon-button:hover {
    background: var(--bino-shell-soft);
  }
  .link {
    min-height: 28px;
    font-size: 13px;
    white-space: nowrap;
    text-decoration: underline;
    text-underline-offset: 3px;
  }
  .hidden-text {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }
  .spinner {
    flex: none;
    width: 16px;
    height: 16px;
    border: 2px solid var(--bino-shell-line);
    border-top-color: var(--bino-shell-accent);
    border-radius: 50%;
    animation: spin 0.7s linear infinite;
  }
  @keyframes spin {
    to { transform: rotate(1turn); }
  }
  @media (pointer: coarse) {
    .icon-button {
      width: 44px;
      height: 44px;
    }
    .link {
      min-height: 44px;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .spinner {
      animation: none;
    }
  }
`;var st=class extends M{static properties={chips:{type:Array},texts:{type:Object}};static styles=[B,C`
    :host {
      display: flex;
      gap: 10px;
      align-items: center;
      min-width: 0;
    }
    ul {
      display: flex;
      gap: 6px;
      align-items: center;
      /* room for the focus ring */
      margin: -3px;
      padding: 3px;
      overflow-x: auto;
      scrollbar-width: none;
    }
    li {
      display: inline-flex;
      gap: 4px;
      align-items: center;
      flex: none;
      min-height: 30px;
      padding: 3px 11px;
      border-radius: 99px;
      background: var(--bino-shell-soft);
      font-size: 13px;
      white-space: nowrap;
    }
    li span {
      max-width: 220px;
      overflow: hidden;
      text-overflow: ellipsis;
    }
    li:has(button) {
      padding-right: 3px;
    }
    li button {
      display: grid;
      place-items: center;
      width: 24px;
      height: 24px;
      border-radius: 50%;
    }
    li button:hover {
      background: var(--bino-shell-line);
    }
    li .icon {
      width: 13px;
      height: 13px;
    }
    .link {
      flex: none;
    }
    @media (pointer: coarse) {
      li {
        min-height: 36px;
      }
      li button {
        width: 32px;
        height: 32px;
      }
    }
  `];render(){return this.chips.length?p`
      <ul aria-label=${this.texts.activeFilters} @wheel=${this._onWheel}>
        ${this.chips.map(e=>p`
          <li><span title=${e.text}>${e.text}</span>${e.changes?p`
            <button type="button" aria-label=${this.texts.remove(e.name)} @click=${()=>this._onRemove(e)}>${L.close}</button>`:""}
          </li>`)}
      </ul>
      ${this.chips.some(e=>e.changes)?p`
        <button type="button" class="link" @click=${this._onReset}>${this.texts.reset}</button>`:""}
    `:""}willUpdate(){this._hadFocus=!!this.renderRoot.activeElement}updated(){this._hadFocus&&!this.renderRoot.activeElement&&[...this.renderRoot.querySelectorAll("li button")].at(-1)?.focus()}_onWheel(e){var t=e.currentTarget,i=t.scrollLeft;t.scrollLeft+=e.deltaY,t.scrollLeft!==i&&e.preventDefault()}_onRemove(e){this.dispatchEvent(new CustomEvent("bino-change",{detail:{changes:e.changes,wait:0},bubbles:!0,composed:!0}))}_onReset(){this.dispatchEvent(new CustomEvent("bino-reset",{bubbles:!0,composed:!0}))}};customElements.define("bino-chips",st);var{I:Mr}=qt;var Xt=r=>r.strings===void 0;var Li={},Zt=(r,e=Li)=>r._$AH=e;var he=oe(class extends G{constructor(r){if(super(r),r.type!==I.PROPERTY&&r.type!==I.ATTRIBUTE&&r.type!==I.BOOLEAN_ATTRIBUTE)throw Error("The `live` directive is not allowed on child or event bindings");if(!Xt(r))throw Error("`live` bindings can only contain a single expression")}render(r){return r}update(r,[e]){if(e===q||e===S)return e;let t=r.element,i=r.name;if(r.type===I.PROPERTY){if(e===t[i])return q}else if(r.type===I.BOOLEAN_ATTRIBUTE){if(!!e===t.hasAttribute(i))return q}else if(r.type===I.ATTRIBUTE&&t.getAttribute(i)===e+"")return q;return Zt(r),e}});var Jt=C`
  bino-picker {
    display: flex;
    flex-direction: column;
    gap: 8px;
    min-height: 0;
  }
  bino-picker ul {
    flex: 1;
    min-height: 0;
    /* room for the focus ring */
    margin: 0 -4px;
    padding: 2px 4px;
    overflow-y: auto;
    overscroll-behavior: contain;
  }
  bino-picker label, bino-picker li button {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    min-height: 32px;
    padding: 4px 8px;
    border-radius: 7px;
    line-height: 1.3;
    text-align: left;
    overflow-wrap: anywhere;
    cursor: pointer;
  }
  bino-picker label:hover, bino-picker li button:hover {
    background: var(--bino-shell-soft);
  }
  bino-picker label span, bino-picker li button span {
    flex: 1;
    min-width: 0;
  }
  bino-picker li button[aria-pressed="true"] {
    font-weight: 600;
  }
  bino-picker input[type="checkbox"] {
    flex: none;
    width: 16px;
    height: 16px;
    margin: 0;
    accent-color: var(--bino-shell-accent);
  }
  bino-picker p {
    margin: 0;
    padding: 4px 8px;
    font-size: 13px;
    color: var(--bino-shell-muted);
  }
  @media (pointer: coarse) {
    bino-picker label, bino-picker li button {
      min-height: 44px;
    }
  }
`,ot=class extends M{static properties={items:{type:Array},values:{type:Array},multiple:{type:Boolean},texts:{type:Object},_search:{state:!0}};constructor(){super(),this._search="",this.addEventListener("keydown",this._onKeydown)}createRenderRoot(){return this}render(){var e=this._found();return p`
      <input type="search" class="field" aria-label=${this.texts.search} placeholder=${this.texts.search} autocomplete="off"
        .value=${he(this._search)} @input=${t=>{this._search=t.target.value}}>
      <ul>${e.map(t=>p`<li>${this._renderItem(t,this.values.includes(t.value))}</li>`)}</ul>
      ${e.length?"":p`<p role="status">${this.texts.nothingFound}</p>`}
    `}_found(){var e=this._search.trim().toLocaleLowerCase();return this.items.filter(function(t){return t.label.toLocaleLowerCase().includes(e)})}_renderItem(e,t){return this.multiple?p`<label><input type="checkbox" value=${e.value} .checked=${he(t)} @change=${()=>this._pick(e)}><span>${e.label}</span></label>`:p`<button type="button" value=${e.value} aria-pressed=${t?"true":"false"} @click=${()=>this._pick(e)}>
      <span>${e.label}</span>${t?L.check:""}</button>`}_pick(e){this.dispatchEvent(new CustomEvent("pick",{detail:e.value}))}_onKeydown(e){if(e.key==="ArrowDown"||e.key==="ArrowUp"){e.preventDefault();var t=Array.from(this.querySelectorAll("input, li button")),i=t.indexOf(e.target);t[Math.max(0,Math.min(i+(e.key==="ArrowDown"?1:-1),t.length-1))].focus()}else e.key==="Enter"&&e.target.type==="search"&&this._search.trim()&&this._found().length&&(e.preventDefault(),this._pick(this._found()[0]))}};customElements.define("bino-picker",ot);var ne=8,at=class extends M{static properties={open:{type:Boolean,reflect:!0},label:{type:String}};static styles=[B,C`
    :host {
      display: block;
    }
    #box {
      position: fixed;
      z-index: 1;
      display: flex;
      flex-direction: column;
      overflow: hidden;
      border: 1px solid var(--bino-shell-line);
      border-radius: 12px;
      background: var(--bino-shell-background);
      box-shadow: 0 12px 34px rgb(0 0 0 / 0.22);
      animation: grow 0.18s cubic-bezier(0.16, 1, 0.3, 1);
    }
    #box:focus-visible {
      outline: none; /* the box itself has the focus only when it opens */
    }
    @keyframes grow {
      from { opacity: 0; transform: scale(0.9); }
    }
    #box ::slotted(*) {
      position: relative; /* a hidden text scrolls with it */
      min-height: 0;
      overflow: hidden auto;
      overscroll-behavior: contain;
    }
    @media (prefers-reduced-motion: reduce) {
      #box {
        animation: none;
      }
    }
  `];constructor(){super(),this.open=!1,this._place=this._place.bind(this),this._onPointerdown=this._onPointerdown.bind(this),this._resize=new ResizeObserver(this._place),this.addEventListener("keydown",this._onKeydown),this.addEventListener("focusout",this._onFocusout)}disconnectedCallback(){super.disconnectedCallback(),this._setOpen(!1)}render(){return p`
      <slot name="button" @click=${this._onClick}></slot>
      <div id="box" role="dialog" aria-label=${this.label} tabindex="-1" ?hidden=${!this.open}><slot></slot></div>`}get _button(){return this.querySelector(':scope > [slot="button"]')}updated(){this._button.setAttribute("aria-haspopup","dialog"),this._button.setAttribute("aria-expanded",this.open?"true":"false"),this.open&&this._place()}_setOpen(e){if(this.open!==e){this.open=e;var t=e?"addEventListener":"removeEventListener";window[t]("resize",this._place),window[t]("scroll",this._place,!0),document[t]("pointerdown",this._onPointerdown,!0),e?this._resize.observe(this._button):this._resize.disconnect(),this.dispatchEvent(new CustomEvent("toggle"))}}close(){this.open&&this._hasFocus()&&ae()&&this._button.focus(),this._setOpen(!1)}_hasFocus(){for(var e=Ue();e;e=e.parentNode||e.host)if(e===this)return!0;return!1}async _onClick(){if(this.open){this.close();return}if(this._setOpen(!0),await new Promise(function(i){setTimeout(i,0)}),!!this.open){var e=window.matchMedia("(pointer: coarse)").matches,t=this.querySelector(":scope > :not([slot])");(!e&&rt(t.shadowRoot||t)||this.renderRoot.getElementById("box")).focus()}}_place(){var e=this._button.getBoundingClientRect();if(!e.width){this._setOpen(!1);return}var t=this.renderRoot.getElementById("box"),i=window.innerHeight-e.bottom-2*ne,n=e.top-2*ne,s=i>=Math.min(300,n);t.style.minWidth=e.width+"px",t.style.maxWidth=window.innerWidth-2*ne+"px";var o=Math.max(ne,Math.min(e.left,window.innerWidth-t.offsetWidth-ne));Object.assign(t.style,{left:o+"px",maxHeight:Math.min(s?i:n,480)+"px",top:s?e.bottom+ne+"px":"auto",bottom:s?"auto":window.innerHeight-e.top+ne+"px",transformOrigin:e.left+e.width/2-o+"px "+(s?"0":"100%")})}_onPointerdown(e){e.composedPath().includes(this)||this.close()}_onFocusout(e){e.relatedTarget&&!this.contains(e.relatedTarget)&&this._setOpen(!1)}_onKeydown(e){!this.open||e.key!=="Escape"||(e.stopPropagation(),this.close())}};customElements.define("bino-popup",at);var Oi=6,Bi=20,qi=2,ei=document.createElement("canvas").getContext("2d"),lt=class extends M{static properties={param:{type:Object},state:{type:Object},epoch:{type:Number},inRow:{type:Boolean,reflect:!0,attribute:"in-row"},texts:{type:Object},_halfTyped:{state:!0},_isOpen:{state:!0}};static styles=[B,Jt,C`
    :host {
      display: block;
    }
    .label {
      display: flex;
      gap: 8px;
      align-items: baseline;
      margin-bottom: 6px;
      font-size: 13px;
      font-weight: 600;
    }
    .label > :first-child {
      min-width: 0;
      overflow-wrap: anywhere;
    }
    .label .side {
      flex: none;
      margin-left: auto;
      font-weight: 400;
      color: var(--bino-shell-muted);
    }
    .note {
      margin: 6px 0 0;
      font-size: 13px;
      line-height: 1.4;
      color: var(--bino-shell-muted);
    }
    .label + .note {
      margin: -2px 0 6px;
    }
    .note.error, .required {
      color: var(--bino-shell-error);
    }
    .locked {
      display: flex;
      gap: 8px;
      margin: 0;
      font-size: 14px;
      color: var(--bino-shell-muted);
    }
    .locked span {
      min-width: 0;
      overflow-wrap: anywhere;
    }
    .picker {
      display: flex;
      align-items: center;
      gap: 8px;
      width: 100%;
      min-height: 36px;
      padding: 5px 10px 5px 12px;
      border: 1px solid var(--bino-shell-line);
      border-radius: 9px;
      line-height: 1.3;
      text-align: left;
    }
    .picker:hover, .picker[aria-expanded="true"] {
      border-color: var(--bino-shell-accent);
    }
    .picker span {
      flex: 1;
      min-width: 0;
      overflow-wrap: anywhere;
      color: var(--bino-shell-muted);
    }
    .picker i {
      font-style: normal;
    }
    .picker b {
      font-weight: 600;
      color: var(--bino-shell-text);
    }
    .popup {
      display: flex;
      flex-direction: column;
      contain: inline-size; /* as wide as the button, however long an option is */
      min-width: 240px;
      padding: 10px;
    }
    :host([in-row]) .popup {
      min-width: 270px;
      padding: 14px;
    }
    :host([in-row]) .locked, :host([in-row]) .picker {
      align-items: center;
      width: auto;
      min-height: 36px;
      white-space: nowrap;
    }
    :host([in-row]) :is(.locked, .picker) span {
      max-width: 260px;
      overflow: hidden;
      text-overflow: ellipsis;
    }
    :host([in-row]) .picker:hover, :host([in-row]) .picker[aria-expanded="true"] {
      border-color: var(--bino-shell-focus);
    }
    :host([in-row]) .picker.error {
      border-color: var(--bino-shell-error);
    }
    .pills {
      display: flex;
      flex-wrap: wrap;
      gap: 6px;
    }
    .pills button {
      max-width: 100%;
      min-height: 34px;
      padding: 0 12px;
      overflow-wrap: anywhere;
      border: 1px solid var(--bino-shell-line);
      border-radius: 99px;
      transition: background-color 0.12s, color 0.12s, transform 0.12s;
    }
    .pills button:hover {
      border-color: var(--bino-shell-muted);
    }
    .pills button:active {
      transform: scale(0.95);
    }
    .pills button[aria-pressed="true"] {
      border-color: var(--bino-shell-accent);
      background: var(--bino-shell-accent);
      color: var(--bino-shell-on-accent);
      font-weight: 600;
    }
    .segments {
      position: relative;
      display: grid;
      grid-auto-flow: column;
      grid-auto-columns: 1fr;
      padding: 2px;
      border: 1px solid var(--bino-shell-line);
      border-radius: 9px;
    }
    .segments button {
      position: relative;
      min-height: 32px;
      padding: 0 8px;
      border-radius: 7px;
      white-space: nowrap;
      transition: color 0.18s;
    }
    .segments button[aria-pressed="true"] {
      color: var(--bino-shell-on-accent);
      font-weight: 600;
    }
    .segments .marker {
      position: absolute;
      top: 2px;
      bottom: 2px;
      left: calc(2px + (100% - 4px) * var(--at) / var(--count));
      width: calc((100% - 4px) / var(--count));
      border-radius: 7px;
      background: var(--bino-shell-accent);
      transition: left var(--bino-shell-glide);
    }
    .field {
      width: 100%;
      min-width: 0;
      min-height: 36px;
      padding: 0 10px;
      border: 1px solid var(--bino-shell-control);
      border-radius: 9px;
      background: var(--bino-shell-background);
    }
    .field[aria-invalid="true"] {
      border-color: var(--bino-shell-error);
    }
    .field::placeholder {
      color: var(--bino-shell-muted);
      opacity: 1;
    }
    .fields {
      display: flex;
      gap: 6px;
      align-items: center;
    }
    input[type="number"] {
      appearance: textfield;
    }
    input[type="number"]::-webkit-outer-spin-button,
    input[type="number"]::-webkit-inner-spin-button {
      appearance: none;
      margin: 0;
    }
    .fields .icon-button {
      width: 36px;
      height: 36px;
      border: 1px solid var(--bino-shell-control);
    }
    .sliders {
      position: relative;
      isolation: isolate;
      height: 28px;
    }
    .sliders::before, .sliders::after {
      content: '';
      position: absolute;
      top: 11px;
      height: 6px;
      border-radius: 3px;
      left: 0;
      right: 0;
      background: var(--bino-shell-line);
    }
    .sliders::after {
      left: var(--from);
      right: var(--rest);
      background: var(--bino-shell-accent);
    }
    .sliders input {
      position: absolute;
      z-index: 1;
      inset: 2px 0;
      width: 100%;
      height: 24px;
      margin: 0;
      appearance: none;
      background: transparent;
      pointer-events: none;
    }
    /* With both at the end only the first one can move. */
    .sliders input.above {
      z-index: 2;
    }
    .sliders input::-webkit-slider-thumb {
      appearance: none;
      width: 24px;
      height: 24px;
      border: 4px solid transparent;
      border-radius: 50%;
      background: var(--bino-shell-accent) padding-box;
      cursor: pointer;
      pointer-events: auto;
    }
    .sliders input::-moz-range-thumb {
      box-sizing: border-box;
      width: 24px;
      height: 24px;
      border: 4px solid transparent;
      border-radius: 50%;
      background: var(--bino-shell-accent) padding-box;
      cursor: pointer;
      pointer-events: auto;
    }
    .sliders input:focus-visible {
      outline: none;
    }
    .sliders input:focus-visible::-webkit-slider-thumb {
      outline: 2px solid var(--bino-shell-focus);
    }
    .sliders input:focus-visible::-moz-range-thumb {
      outline: 2px solid var(--bino-shell-focus);
    }
    @media (pointer: coarse) {
      .field {
        min-height: 44px;
        font-size: 16px; /* with a smaller one iOS zooms into the page */
      }
      .pills button, .segments button, .picker, :host([in-row]) .picker {
        min-height: 44px;
      }
      .fields .icon-button {
        width: 44px;
        height: 44px;
      }
    }
  `];constructor(){super(),this._typed=new Map,this._halfTyped=!1,this._isOpen=!1}willUpdate(e){e.has("epoch")&&(this._forgetTyped(),this._close())}_forgetTyped(){this._typed.clear(),this._halfTyped=!1,this.renderRoot.querySelectorAll("input").forEach(function(e){e.validity.badInput&&(e.value="")})}_close(){this.renderRoot.querySelector("bino-popup")?.close()}render(){var{param:e,state:t,texts:i}=this,n="param-"+e.name,s=this._typed.size>0,o=this._halfTyped?i.badValue:s?"":t.refused?t.refused.reason:t.missing?e.type==="select"?i.chooseValue:ye(e)?i.chooseRange:i.badValue:"",d=[e.description?n+"-desc":"",e.optionsFailed?n+"-options":"",o?n+"-error":""].filter(Boolean).join(" ")||S,l={id:n,label:we(e),describedBy:d,invalid:!!o};if(this.inRow&&t.fixed)return this._renderLockedInRow(l);var b=p`
      ${t.fixed?this._renderLocked(l):this._renderControl(l)}
      ${e.optionsFailed?p`<p class="note error" id="${n}-options">${i.optionsFailed}</p>`:""}
      ${o?p`<p class="note error" id="${n}-error">${o}</p>`:""}
    `;return this.inRow?this._renderPopup({...l,id:n+"-button"},t.missing?i.choose:t.values.length>qi?String(t.values.length):Y(e,t.values,t.max,i),b):b}_renderPopup({id:e,label:t,describedBy:i,invalid:n},s,o){return p`
      <bino-popup .label=${t} @toggle=${d=>{this._isOpen=d.target.open}}>
        <button slot="button" type="button" class="picker ${n||this.param.optionsFailed?"error":""}" id=${e} aria-describedby=${i}
          title=${this.inRow?t+": "+s:S}>
          <span>${t}${this.param.required?p`<i class="required" aria-hidden="true">*</i><i class="hidden-text"> (${this.texts.required})</i>`:""}: <b>${s}</b></span>${L.down}
        </button>
        <div class="popup">${o}</div>
      </bino-popup>`}_renderLabel({id:e,label:t},i,n){var s=p`${t}${this.param.required&&!this.state.fixed?p`<span class="required" aria-hidden="true">*</span>`:""}${this.param.required&&!this.state.fixed&&this.param.type==="select"?p`<span class="hidden-text"> (${this.texts.required})</span>`:""}`;return p`
      <div class="label">
        ${n?p`<label for=${n}>${s}</label>`:p`<span id="${e}-label">${s}</span>`}
        ${i?p`<span class="side">${i}</span>`:""}
      </div>
      ${this._renderDescription(e)}`}_renderDescription(e){return this.param.description?p`<p class="note" id="${e}-desc">${this.param.description}</p>`:""}_renderLocked(e){var{param:t,state:i,texts:n}=this;return p`
      ${this._renderLabel(e)}
      <p class="locked" id=${e.id}>${L.lock}<span>${Y(t,i.values,i.max,n)} (${n.locked})</span></p>`}_renderLockedInRow({id:e,label:t}){var{param:i,state:n,texts:s}=this,o=t+": "+Y(i,n.values,n.max,s),d=" ("+s.locked+")"+(i.description?" "+i.description:"");return p`<p class="locked" id=${e} title=${o+d}>${L.lock}<span>${o}<span class="hidden-text">${d}</span></span></p>`}_renderControl(e){var{param:t,state:i}=this,n=t.options||{};switch(t.type){case"select":return this._renderSelect(e);case"number_range":return ye(t)?this._renderSliders(e):this._renderRange(e,n);case"number":return p`
          ${this._renderLabel(e,"",e.id)}
          <div class="fields">
            ${this._renderStep(e,-1,n.min)}
            ${this._renderField(e,"number",t.name,i.values[0],n)}
            ${this._renderStep(e,1,n.max)}
          </div>`;default:{var s=t.type==="date"?"date":t.type==="date_time"?"datetime-local":"text";return p`
          ${this._renderLabel(e,"",e.id)}
          ${this._renderField(e,s,t.name,i.values[0],n)}`}}}_renderField(e,t,i,n,s){return p`<input type=${t} class="field" id=${e.id} name=${i} aria-label=${e.name||S}
      .value=${he(this._typed.get(i)??(n||""))}
      placeholder=${this.param.default??""} min=${s.min??S} max=${s.max??S} step=${s.step??S}
      aria-required=${this.param.required&&i===this.param.name?"true":S} aria-invalid=${e.invalid?"true":"false"}
      aria-describedby=${e.describedBy} autocomplete="off"
      @input=${this._onType} @change=${o=>this._send(o.target,!1)} @blur=${o=>this._send(o.target,!0)} @keydown=${this._onKeydown}>`}_renderStep({label:e},t,i){var{param:n,state:s,texts:o}=this,d=parseFloat(this._typed.get(n.name)??s.values[0]);return p`<button type="button" class="icon-button" tabindex="-1" aria-label="${e}: ${t<0?o.less:o.more}"
      aria-disabled=${i!==void 0&&d*t>=i*t?"true":"false"} @click=${()=>this._onStep(t)}>
      ${t<0?L.less:L.more}</button>`}_renderRange(e,t){var{param:i,state:n,texts:s}=this,o=e.invalid&&!!n.refused&&n.refused.value!==n.values[0],d=e.invalid&&!(o&&n.refused.value===n.max),l=(b,f,_)=>({...e,id:b,name:e.label+" "+f,invalid:_});return p`
      ${this._renderLabel(e,"",e.id)}
      <div class="fields">
        ${this._renderField(l(e.id,s.minimum,d),"number",i.name,n.values[0],t)}
        <span>${s.to}</span>
        ${this._renderField(l(e.id+"-max",s.maximum,o),"number",i.name+"_max",n.max,t)}
      </div>`}_renderSliders(e){var{param:t,state:i,texts:n}=this,{min:s,max:o,step:d}=t.options,[l,b]=Ie(t,this._typed.get(t.name)??i.values[0],this._typed.get(t.name+"_max")??i.max),f=c=>o>s?(c-s)/(o-s)*100:0,_=(c,k,$,E,R)=>p`
      <input type="range" id=${c} name=${k} class=${R?"above":""} aria-label="${e.label} ${E}"
        min=${s} max=${o} step=${d??1} .value=${he(String($))}
        aria-describedby=${e.describedBy} @input=${this._onSlide} @change=${this._onSlid}>`;return p`
      ${this._renderLabel(e,n.number(String(l))+" "+n.to+" "+n.number(String(b)),e.id)}
      <div class="sliders" style="--from: ${f(l)}%; --rest: ${100-f(b)}%">
        ${_(e.id,t.name,l,n.minimum,f(l)>50)}
        ${_(e.id+"-max",t.name+"_max",b,n.maximum,!1)}
      </div>
      ${i.missing&&!this._typed.size?p`
        <button type="button" class="link" @click=${this._onFullRange}>${n.fullRange}</button>`:""}`}_renderSelect(e){var{param:t,state:i,texts:n}=this,s=De(t,i.values,n),o=!i.values.length,d=t.required&&!t.multiple?n.choose:Y(t,[],"",n),l=c=>o?c.value==="":i.values.includes(c.value);if(s.length<=Oi&&s.every(c=>c.label.length<=Bi)){var b=!t.multiple&&s.length>1&&s.length*(this._widthOf(s)+16)<=232,f=s.findIndex(l);return p`
        ${this._renderLabel(e,o&&f<0?d:t.multiple?n.chosen(i.values.length):"")}
        <div id=${e.id} class=${b?"segments":"pills"} role="group" aria-labelledby="${e.id}-label" aria-describedby=${e.describedBy}
          style="--count: ${s.length}; --at: ${f}">
          ${b&&f>=0?p`<span class="marker"></span>`:""}
          ${s.map(c=>p`<button type="button" value=${c.value} aria-pressed=${l(c)?"true":"false"}
            @click=${()=>this._onPick(c.value,!0)}>${c.label}</button>`)}
        </div>`}this._canBeNone()&&!t.multiple&&!s.some(c=>c.value==="")&&s.unshift({value:"",label:n.none});var _=this._isOpen?p`
      <bino-picker .items=${s} .values=${o?[""]:i.values} .multiple=${!!t.multiple} .texts=${n}
        @pick=${c=>this._onPick(c.detail)}></bino-picker>`:"";return this.inRow?p`${this._renderLabel(e,t.multiple?o?d:n.chosen(i.values.length):"")}${_}`:p`
      ${this._renderDescription(e.id)}
      ${this._renderPopup(e,o?d:t.multiple?String(i.values.length):Y(t,i.values,"",n),_)}`}_widthOf(e){var{fontSize:t,fontFamily:i}=getComputedStyle(this);return ei.font="600 "+t+" "+i,Math.max(...e.map(n=>ei.measureText(n.label).width))}_canBeNone(){return!this.param.required&&!this.param.default}_onPick(e,t){var{param:i,state:n,texts:s}=this,o=n.values.filter(b=>b!==e),d=o.length<n.values.length,l;if(i.multiple)l=De(i,d?o:o.concat(e),s).map(b=>b.value).filter(b=>b===e?!d:o.includes(b));else{if(d&&!(t&&this._canBeNone()))return;l=d||!e?[]:[e]}!l.length&&i.allowEmpty&&(i.multiple||i.default)&&(l=[""]),i.multiple||this._close(),this._change({[i.name]:l},i.multiple?400:0)}_onType(e){this._typed.set(e.target.name,e.target.value),this._halfTyped=!1,this.requestUpdate()}_onKeydown(e){if(e.key==="Enter"&&!e.isComposing){if(this._send(e.target,!0),!this._isOpen||e.target.validity.badInput)return;e.preventDefault(),this._close()}else e.key==="Escape"&&this._isOpen&&(this._forgetTyped(),this.requestUpdate())}_send(e,t){var{name:i,value:n,type:s,validity:o}=e;if(!(!this._typed.has(i)&&!o.badInput)){if(o.badInput){this._halfTyped=t;return}if(!(!t&&s.startsWith("date")&&n&&n<"1000")){this._typed.delete(i),this.requestUpdate(),n=n.trim();var d=(i===this.param.name?this.state.values[0]:this.state.max)||"";n!==d&&this._change({[i]:n?[n]:null},0)}}}_onStep(e){var t=this.renderRoot.getElementById("param-"+this.param.name);e<0?t.stepDown():t.stepUp(),this._typed.set(t.name,t.value),this._send(t,!0)}_onSlide(e){var[t,i]=this.renderRoot.querySelectorAll(".sliders input");parseFloat(t.value)>parseFloat(i.value)&&(e.target===t?t.value=i.value:i.value=t.value),this._typed.set(t.name,t.value),this._typed.set(i.name,i.value),this.requestUpdate()}_onFullRange(){this._onSlide({}),this.renderRoot.querySelector(".sliders input").focus(),this._onSlid()}_onSlid(){var e=Object.fromEntries(Array.from(this._typed,([t,i])=>[t,[i]]));this._typed.clear(),this._change(e,0)}_change(e,t){var{param:i,state:n}=this,s=xe(z(i),"",e);this.state={...n,values:i.name in e?re(i,s):n.values,max:i.name+"_max"in e?le(i,s):n.max,refused:null},this.dispatchEvent(new CustomEvent("bino-change",{detail:{changes:e,wait:t},bubbles:!0,composed:!0}))}};customElements.define("bino-filter",lt);var ht=class extends M{static properties={params:{type:Array},query:{type:String},pageQuery:{type:String},invalid:{type:Array},fixed:{type:Object},canReset:{type:Boolean},epoch:{type:Number},row:{type:Boolean,reflect:!0},texts:{type:Object}};static styles=[B,C`
    :host {
      display: block;
    }
    bino-filter + bino-filter {
      margin-top: 16px;
    }
    .link {
      margin-top: 10px;
    }
    :host([row]) {
      display: flex;
      flex-wrap: wrap;
      gap: 8px 10px;
      align-items: center;
    }
    :host([row]) > div {
      display: contents;
    }
    :host([row]) :is(bino-filter, .link) {
      margin-top: 0;
    }
  `];render(){return p`
      <div role="group" aria-label=${this.texts.filters}>
        ${this.params.map(e=>p`
          <bino-filter .param=${e} .state=${this._stateOf(e)} .epoch=${this.epoch} .inRow=${this.row} .texts=${this.texts}></bino-filter>`)}
      </div>
      ${this.canReset?p`<button type="button" class="link" @click=${this._onReset}>${this.texts.resetAll}</button>`:""}
    `}_stateOf(e){var t=this.fixed[e.name];if(t)return{fixed:!0,values:t.filter(Boolean),max:this.fixed[e.name+"_max"]?.[0]||""};var i=K(this.query,z(e))===K(this.pageQuery,z(e));return{values:re(e,this.query),max:le(e,this.query),missing:He(e,this.query),refused:i&&this.invalid.find(n=>n.name===e.name)}}_onReset(){this.dispatchEvent(new CustomEvent("bino-reset",{bubbles:!0,composed:!0}))}};customElements.define("bino-filters",ht);var $e=class extends G{constructor(e){if(super(e),this.it=S,e.type!==I.CHILD)throw Error(this.constructor.directiveName+"() can only be used in child bindings")}render(e){if(e===S||e==null)return this._t=void 0,this.it=e;if(e===q)return e;if(typeof e!="string")throw Error(this.constructor.directiveName+"() called with a non-string value");if(e===this.it)return this._t;this.it=e;let t=[e];return t.raw=t,this._t={_$litType$:this.constructor.resultType,strings:t,values:[]}}};$e.directiveName="unsafeHTML",$e.resultType=1;var ti=oe($e);var dt=class extends M{static properties={markup:{type:String},line:{type:Boolean,reflect:!0}};static styles=[B,C`
    :host {
      display: block;
      font-size: 14px;
      line-height: 1.5;
      overflow-wrap: anywhere;
    }
    p, h1, h2, h3, h4, h5, h6 {
      margin: 0;
      font-size: inherit;
    }
    a {
      padding: 4px 0; /* a larger target, the lines stay where they are */
      color: inherit;
      text-underline-offset: 3px;
    }
    img {
      max-width: 100%;
      vertical-align: middle;
    }
    small {
      display: block;
      font-size: 13px;
      font-weight: 400;
      line-height: 1.4;
      color: var(--bino-shell-muted);
    }
    /* A logo with the name next to it, and a small line below the name. */
    :host([place="header"]) {
      font-size: 17px;
      font-weight: 700;
      line-height: 1.2;
    }
    :host([place="header"]) img {
      height: 34px;
    }
    .logo {
      display: flex;
      flex-wrap: wrap;
      gap: 6px 10px;
      align-items: center;
    }
    .logo > span {
      flex: 1 1 90px;
      min-width: 0;
    }
    :host([line]) {
      display: flex;
      flex-wrap: wrap;
      font-size: 13px;
      gap: 4px 16px;
      align-items: center;
    }
    :host([line]) > * {
      flex: none;
      max-width: 100%;
    }
    :host([line]) a {
      padding: 5px 0;
    }
    :host([line]) small {
      display: inline;
      margin-left: 6px;
    }
    :host([line][place="header"]) {
      flex-wrap: nowrap;
      font-size: 17px;
      white-space: nowrap;
      /* room for the focus ring */
      margin: -3px;
      padding: 3px;
      overflow: hidden;
    }
    :host([line][place="header"]) > * {
      flex: 0 1 auto;
      min-width: 0;
      overflow: hidden;
      text-overflow: ellipsis;
    }
    :host([line]) .logo {
      flex-wrap: nowrap;
    }
    :host([line]) .logo > span {
      flex: 0 1 auto;
      overflow: hidden;
      text-overflow: ellipsis;
    }
    :host([line]) .logo > :not(span) {
      flex: none;
    }
  `];render(){return ti(this.markup||"")}updated(){this.getAttribute("place")==="header"&&this.renderRoot.querySelectorAll("p").forEach(function(e){if(!(e.childNodes.length<2||!e.firstChild.matches?.("img, a:has(> img)"))){var t=document.createElement("span");t.append(...[...e.childNodes].slice(1)),e.append(t),e.classList.add("logo")}}),this.renderRoot.querySelectorAll("a[href]").forEach(function(e){var t=document.createElement("a");t.href=e.getAttribute("href"),!(!t.protocol.startsWith("http")||t.origin===window.location.origin)&&(e.setAttribute("target","_blank"),e.setAttribute("rel",((e.getAttribute("rel")||"")+" noopener").trim()))})}};customElements.define("bino-markup",dt);var ze=4;function Fi(r){var e=r.split(/[^\p{L}\p{N}]+/u).filter(Boolean);return e.length>1?e[0][0]+e[1][0]:(e[0]||r).slice(0,2)}function ii(r){var e=[];return r.forEach(function(t){var i=e.at(-1);i&&i.title===t.group?i.entries.push(t):e.push({title:t.group,entries:[t]})}),e}var pt=class extends M{static properties={entries:{type:Array},current:{type:Object},loading:{type:Boolean},query:{type:String},folded:{type:Boolean,reflect:!0},tabs:{type:Boolean,reflect:!0},texts:{type:Object},_tip:{state:!0},_rest:{state:!0}};static styles=[B,C`
    :host {
      display: block;
    }
    nav {
      position: relative;
    }
    h2 {
      margin: 0 0 6px;
      font-size: 13px;
      font-weight: 600;
      color: var(--bino-shell-muted);
    }
    .group + .group {
      margin-top: 14px;
    }
    a {
      position: relative;
      display: flex;
      gap: 10px;
      align-items: center;
      min-height: 40px;
      margin: 0 -10px;
      padding: 4px 10px;
      border-radius: 8px;
      color: inherit;
      font-weight: 500;
      line-height: 1.3;
      text-decoration: none;
      overflow-wrap: anywhere;
      -webkit-tap-highlight-color: transparent;
    }
    a:hover {
      background: color-mix(in srgb, var(--bino-shell-soft) 55%, transparent);
    }
    a[aria-current] {
      font-weight: 650;
    }
    .title {
      flex: 1;
    }
    .initials {
      display: none;
    }
    #marker {
      position: absolute;
      border-radius: 8px;
      background: var(--bino-shell-soft);
    }
    #marker.placed {
      transition: left var(--bino-shell-glide), top var(--bino-shell-glide),
        width var(--bino-shell-glide), height var(--bino-shell-glide);
    }
    :host([folded]) h2 {
      display: none;
    }
    :host([folded]) .group + .group {
      margin-top: 8px;
      border-top: 1px solid var(--bino-shell-line);
      padding-top: 8px;
    }
    :host([folded]) a {
      justify-content: center;
      width: 40px;
      margin: 0 auto;
      padding: 0;
    }
    :host([folded]) .initials {
      display: block;
    }
    :host([folded]) a[aria-busy="true"] .initials {
      display: none;
    }
    #tip {
      position: fixed;
      z-index: 1;
      transform: translateY(-50%);
      max-width: 260px;
      padding: 5px 10px;
      border-radius: 8px;
      background: var(--bino-shell-text);
      color: var(--bino-shell-background);
      font-size: 13px;
      overflow-wrap: anywhere;
      pointer-events: none;
    }
    .tabs {
      display: flex;
      gap: ${ze}px;
    }
    .tabs > li {
      flex: none;
    }
    .tab {
      position: relative;
      display: flex;
      gap: 6px;
      align-items: center;
      max-width: 240px;
      height: 38px;
      min-height: 0;
      margin: 0;
      padding: 0 14px;
      border-radius: 8px;
      color: var(--bino-shell-muted);
      font-weight: 550;
      white-space: nowrap;
      transition: color 0.18s;
    }
    .tab:is(:hover, [aria-current], [aria-expanded="true"]) {
      background: none;
      color: var(--bino-shell-text);
    }
    .tab[aria-current] {
      font-weight: 550; /* a bold one would move the others */
    }
    .tab span {
      overflow: hidden;
      text-overflow: ellipsis;
    }
    .tab .icon {
      width: 14px;
      height: 14px;
    }
    .tab .spinner {
      width: 14px;
      height: 14px;
    }
    a.tab .spinner {
      position: absolute;
      right: 2px;
      width: 10px;
      height: 10px;
    }
    .links {
      width: max-content;
      min-width: 220px;
      max-width: 320px;
      padding: 10px 20px;
    }
    .links a[aria-current] {
      background: var(--bino-shell-soft);
    }
    @media (pointer: coarse) {
      a {
        min-height: 44px;
      }
      .tab {
        height: 44px;
      }
    }
  `];constructor(){super(),this.entries=[],this._tip=null,this._rest=[],this._resize=new ResizeObserver(this._layout.bind(this))}render(){return p`
      <nav aria-label=${this.texts.menu} @keydown=${this._onKeydown}>
        <span id="marker"></span>
        ${this.tabs?this._renderTabs():this._renderGroups(this.entries)}
      </nav>
      ${this.folded&&this._tip?p`<span id="tip" aria-hidden="true" style=${Fe(this._tip.place)}>${this._tip.title}</span>`:""}
    `}_renderGroups(e){return ii(e).map(t=>p`
      <div class="group">
        ${t.title?p`<h2>${t.title}</h2>`:""}
        <ul>${t.entries.map(i=>p`<li>${this._renderLink(i)}</li>`)}</ul>
      </div>`)}_renderTabs(){return p`
      <ul class="tabs">
        ${this._tabGroups().map(e=>p`<li>${e.title?this._renderGroupTab(e):this._renderLink(e.entries[0],!0)}</li>`)}
        <li>${this._renderPopup(this.texts.morePages,S,!1,p`<span>${this.texts.morePages}</span>${L.down}`,this._renderGroups(this._rest))}</li>
      </ul>`}_tabGroups(){return ii(this.entries).flatMap(function(e){return e.title?[e]:e.entries.map(function(t){return{entries:[t]}})})}_renderGroupTab(e){var t=e.entries.includes(this.current)&&this.current,i=t?e.title+": "+t.title:e.title;return this._renderPopup(e.title,i,!!t,p`
      ${t?p`<span>${e.title}:</span><span class="title">${t.title}</span>`:p`<span class="title">${e.title}</span>`}
      ${t&&this.loading?p`<span class="spinner"></span>`:L.down}`,p`<ul>${e.entries.map(n=>p`<li>${this._renderLink(n)}</li>`)}</ul>`)}_renderPopup(e,t,i,n,s){return p`
      <bino-popup .label=${e}>
        <button slot="button" type="button" class="tab" title=${t} aria-current=${i?"true":S}>${n}</button>
        <div class="links" @click=${this._onLinkClick}>${s}</div>
      </bino-popup>`}_onLinkClick(e){e.target.closest("a")&&e.currentTarget.closest("bino-popup").close()}_renderLink(e,t){var i=e===this.current,n=i&&this.loading,s=K(this.query,e.params||[]),o=l=>this._showTip(l.currentTarget,e.title),d=()=>{this._tip=null};return p`
      <a class=${t?"tab":S} href=${e.path+(s?"?"+s:"")}
        aria-current=${i?"page":S} aria-busy=${n?"true":S} title=${t?e.title:S}
        @pointerenter=${o} @pointerleave=${d} @focus=${o} @blur=${d}>
        <span class="initials" aria-hidden="true">${Fi(e.title)}</span>
        <span class="title ${this.folded?"hidden-text":""}">${e.title}</span>
        ${n?p`<span class="spinner"></span>`:""}
      </a>`}firstUpdated(){this._resize.observe(this.renderRoot.querySelector("nav"))}updated(){this._layout()}_layout(){this.tabs&&this._fitTabs(),this._placeMarker()}_fitTabs(){var e=this.renderRoot.querySelector(".tabs"),t=Array.from(e.children);t.forEach(function(_){_.hidden=!1});var i=t.map(function(_){return Math.ceil(_.getBoundingClientRect().width)+ze}),n=t.pop(),s=e.clientWidth+ze-i.pop(),o=t.findIndex(function(_){return _.querySelector(".tab[aria-current]")}),d=i.reduce(function(_,c){return _+c},0)<=e.clientWidth+ze;o>=0&&(s-=i[o]);var l=!1;t.forEach(function(_,c){d||c===o||(l||=i[c]>s,s-=i[c],_.hidden=l)}),n.hidden=d;var b=this._tabGroups().filter(function(_,c){return t[c].hidden}).flatMap(function(_){return _.entries});(b.length!==this._rest.length||b.some((_,c)=>_!==this._rest[c]))&&(this._rest=b);var f=this.renderRoot.activeElement;f&&!f.offsetHeight&&ae()&&this.focusCurrent()}focusCurrent(){var e=Array.from(this.renderRoot.querySelectorAll("a, .tab")).filter(function(i){return i.offsetHeight}),t=e.find(function(i){return i.hasAttribute("aria-current")})||e[0];return t?.focus({preventScroll:!0}),!!t}_placeMarker(){var e=this.renderRoot.getElementById("marker"),t=this.renderRoot.querySelector(this.tabs?".tab[aria-current]":"a[aria-current]");e.hidden=!t||!t.offsetHeight,!e.hidden&&(e.style.left=t.offsetLeft+"px",e.style.top=t.offsetTop+"px",e.style.width=t.offsetWidth+"px",e.style.height=t.offsetHeight+"px",e.offsetTop,e.classList.add("placed"))}_showTip(e,t){var i=e.getBoundingClientRect();this._tip={title:t,place:{left:i.right+16+"px",top:i.top+i.height/2+"px"}}}_onKeydown(e){e.key==="Escape"&&(this._tip=null)}};customElements.define("bino-menu",pt);var ut=class extends M{static properties={at:{type:Number},count:{type:Number},locked:{type:Boolean},texts:{type:Object}};static styles=[B,C`
    :host {
      display: flex;
      gap: 2px;
      align-items: center;
      white-space: nowrap;
    }
    p {
      min-width: 104px;
      margin: 0;
      padding: 0 6px;
      font-weight: 600;
      font-variant-numeric: tabular-nums;
      text-align: center;
    }
  `];render(){return p`
      ${this._renderButton(-1,L.previous,this.texts.previousPage,this.at>0)}
      <p role="status" aria-live="polite">${this.texts.pageOf(this.at+1,this.count)}</p>
      ${this._renderButton(1,L.next,this.texts.nextPage,this.at<this.count-1)}
    `}_renderButton(e,t,i,n){return p`<button type="button" class="icon-button" title=${i} aria-label=${i}
      aria-disabled=${n&&!this.locked?"false":"true"} @click=${()=>this._onClick(e)}>${t}</button>`}_onClick(e){this.dispatchEvent(new CustomEvent("bino-turn",{detail:e,bubbles:!0,composed:!0}))}};customElements.define("bino-pager",ut);var ct=class extends M{static properties={text:{type:String},late:{type:Boolean},texts:{type:Object}};static styles=[B,C`
    :host {
      display: flex;
      gap: 12px;
      align-items: center;
      font-size: 14px;
      color: #ffffff;
    }
    :host([shown]) {
      padding: 10px 16px;
      border-radius: 12px;
      background: #11161a;
      box-shadow: 0 10px 30px rgb(0 0 0 / 0.35);
      animation: rise 0.18s cubic-bezier(0.16, 1, 0.3, 1);
    }
    @keyframes rise {
      from { opacity: 0; transform: translateY(6px); }
    }
    p {
      margin: 0;
      overflow-wrap: anywhere;
    }
    .spinner {
      border-color: #4a555b;
      border-top-color: #5cdae5;
    }
    button {
      min-height: 30px;
      color: #5cdae5;
      font-weight: 650;
      white-space: nowrap;
    }
    :focus-visible {
      outline-color: #5cdae5;
    }
    @media (prefers-reduced-motion: reduce) {
      :host([shown]) {
        animation: none;
      }
    }
  `];render(){return p`
      ${this.text?p`<span class="spinner"></span>`:""}
      <p role="status" aria-live="polite">${this.text}${this.late?" "+this.texts.late:""}</p>
      ${this.late?p`<button type="button" @click=${this._onCancel}>${this.texts.cancel}</button>`:""}
    `}_onCancel(){this.dispatchEvent(new CustomEvent("bino-cancel",{bubbles:!0,composed:!0}))}};customElements.define("bino-status",ct);var ri=["fluent","paged"],ft=class extends M{static properties={view:{type:String},small:{type:Boolean},texts:{type:Object}};static styles=[B,C`
    div {
      position: relative;
      display: grid;
      grid-auto-flow: column;
      grid-auto-columns: minmax(0, 1fr);
      padding: 2px;
      border: 1px solid var(--bino-shell-line);
      border-radius: 9px;
      font-size: 13px;
    }
    button {
      position: relative;
      display: flex;
      flex-wrap: wrap; /* without room the name goes below the icon, out of view */
      gap: 0 6px;
      justify-content: center;
      height: 32px;
      padding: 0 10px;
      overflow: hidden;
      line-height: 32px;
      border-radius: 7px;
      white-space: nowrap;
      transition: color 0.18s;
    }
    button .icon {
      height: inherit;
    }
    .tight span {
      flex-basis: 100%;
    }
    button[aria-pressed="true"] {
      color: var(--bino-shell-on-accent);
      font-weight: 600;
    }
    .marker {
      position: absolute;
      top: 2px;
      bottom: 2px;
      left: calc(2px + (100% - 4px) * var(--at) / 2);
      width: calc((100% - 4px) / 2);
      border-radius: 7px;
      background: var(--bino-shell-accent);
      transition: left var(--bino-shell-glide), scale var(--bino-shell-glide);
    }
    div:active .marker {
      scale: 0.94 0.84;
    }
    @media (pointer: coarse) {
      button {
        min-width: 44px;
        height: 44px;
        line-height: 44px;
      }
    }
  `];render(){return p`
      <div role="group" aria-label=${this.texts.view} style="--at: ${ri.indexOf(this.view)}">
        <span class="marker"></span>
        ${ri.map(e=>p`<button type="button" value=${e} title=${this.texts.views[e].label} aria-label=${this.texts.views[e].label}
          aria-pressed=${e===this.view?"true":"false"} @click=${()=>this._onClick(e)}>${L[e]}${this.small?"":p`<span>${this.texts.views[e].name}</span>`}</button>`)}
      </div>
    `}firstUpdated(){new ResizeObserver(()=>this._hideNames()).observe(this)}_hideNames(){var e=this.renderRoot.querySelector("div");e.classList.remove("tight");var t=Array.from(e.querySelectorAll("button span"));e.classList.toggle("tight",t.some(i=>i.offsetTop>=i.parentElement.clientHeight))}updated(e){this._hideNames(),!(!e.get("view")||window.matchMedia("(prefers-reduced-motion: reduce)").matches)&&this.renderRoot.querySelector(".marker").animate([{scale:"1 1"},{scale:"1.14 0.78",offset:.4},{scale:"1 1"}],{duration:280,easing:"ease-out"})}_onClick(e){e!==this.view&&this.dispatchEvent(new CustomEvent("bino-view",{detail:e,bubbles:!0,composed:!0}))}};customElements.define("bino-view-switch",ft);var O=window.__binoServeConfig||{},We=O.menu||[],D=O.queryParams||[],je=O.missingParams||[],de=O.invalidParams||[],Ae=O.fixedParams||{},N=O.currentPath||"/",pi=O.currentURL||"/",pe=O.readAt,Ve=O.initialContextBase64||"",y=nt(document.documentElement.lang),ni="bino-serve-folded",si="bino-serve-view:"+O.id,oi=!!O.shell?.viewSwitch,Ui={ArrowLeft:-1,ArrowUp:-1,PageUp:-1,Home:-1/0,ArrowRight:1,ArrowDown:1,PageDown:1,End:1/0},Ni='#side, bino-menu, bino-filters, input, textarea, select, [contenteditable], [role="menu"], [role="listbox"], [role="slider"]';function Q(){return window.location.pathname+window.location.search}function ke(r){return new URL(r,window.location.origin).pathname}function ue(r){return We.find(function(e){return ke(e.path)===ke(r)})}function mt(r,e){return e?r+"?"+e:r}function Hi(r){var e=document.createElement("p");return e.textContent=r,e.outerHTML}function ai(r){try{return window.localStorage.getItem(r)}catch{return null}}function li(r,e){try{window.localStorage.setItem(r,e)}catch{}}function hi(r){return new DOMParser().parseFromString(Ut(r),"text/html").querySelector("bn-context")}function di(r){return r.composedPath().some(function(e){return e.matches?.(Ni)})}function gt(r){return new Promise(function(e){setTimeout(e,r)})}function Se(r,e,t){return Object.assign(new Error(r),{help:e,id:t})}async function ui(r,e){try{var t=await fetch(r,{headers:{"X-Requested-With":"bino-serve"},signal:e});return{response:t,text:await t.text()}}catch{throw Se(y.noAnswer)}}async function Ii(r,e){await Promise.all(Array.from(r.querySelectorAll("bn-dataset[src], bn-datasource[src]"),async function(t){var i=await ui(t.getAttribute("src"),e);i.response.ok&&(t.textContent=i.text,t.removeAttribute("src"))}))}var bt=class extends M{static properties={narrow:{type:Boolean,reflect:!0},topbar:{type:Boolean,reflect:!0},folded:{type:Boolean,reflect:!0},sheetOpen:{type:Boolean,reflect:!0,attribute:"sheet-open"},chromeless:{type:Boolean,reflect:!0},_path:{state:!0},_query:{state:!0},_epoch:{state:!0},_loading:{state:!0},_busy:{state:!0},_covered:{state:!0},_loadingText:{state:!0},_late:{state:!0}};static styles=[B,C`
    :host {
      display: grid;
      grid: 'side bar' auto 'side content' minmax(0, 1fr) / 272px minmax(0, 1fr);
      width: 100%;
      height: 100%;
      background: var(--bino-shell-canvas);
      transition: grid-template-columns var(--bino-shell-glide);
    }
    :host([folded]) {
      grid-template-columns: 64px minmax(0, 1fr);
    }
    :host([narrow]) {
      grid: 'bar' auto 'content' minmax(0, 1fr) / minmax(0, 1fr);
    }
    :host([topbar]) {
      grid: 'top' auto 'content' minmax(0, 1fr) 'foot' auto / minmax(0, 1fr);
    }
    :host([chromeless]) {
      grid: 'content' minmax(0, 1fr) / minmax(0, 1fr);
    }
    :host([chromeless]) :is(#side, #bar, #top, #foot) {
      display: none;
    }
    #side, #bar, #top, #foot, #pager, bino-status {
      font: 15px/1.45 var(--bino-font-sans);
    }
    #side, #bar, #top, #foot, #pager {
      color: var(--bino-shell-text);
      color-scheme: var(--bino-shell-scheme);
      background: var(--bino-shell-background);
    }
    #side {
      grid-area: side;
      position: relative;
      z-index: 2;
      display: flex;
      flex-direction: column;
      overflow: hidden auto;
      border-right: 1px solid var(--bino-shell-line);
      padding-left: env(safe-area-inset-left, 0px);
    }
    #head {
      display: flex;
      gap: 8px;
      align-items: center;
      flex: none;
      padding: calc(14px + env(safe-area-inset-top, 0px)) 8px 14px 16px;
    }
    #head bino-markup {
      flex: 1;
      min-width: 0;
    }
    #middle {
      position: relative; /* a hidden text in a filter scrolls with it */
      flex: 1;
      min-height: 160px;
      overflow: hidden auto;
      overscroll-behavior: contain;
      scrollbar-width: thin;
    }
    #middle > * {
      padding: 14px 16px;
      border-top: 1px solid var(--bino-shell-line);
    }
    #read-at {
      margin: 0;
      font-size: 13px;
      color: var(--bino-shell-muted);
    }
    #side #footer {
      flex: none;
      padding: 14px 16px calc(14px + env(safe-area-inset-bottom, 0px));
      border-top: 1px solid var(--bino-shell-line);
    }
    :host([folded]) #head, :host([folded]) #middle > * {
      padding-left: 12px;
      padding-right: 12px;
    }
    :host([folded]) #fold {
      width: 40px;
    }
    #top {
      grid-area: top;
      z-index: 13; /* its menus open over the report and over a message */
      min-width: 0;
      border-bottom: 1px solid var(--bino-shell-line);
      padding: env(safe-area-inset-top, 0px) env(safe-area-inset-right, 0px) 0 env(safe-area-inset-left, 0px);
    }
    #routes {
      display: flex;
      gap: 10px 16px;
      align-items: center;
      min-height: 52px;
      padding: 8px 16px;
    }
    #routes bino-markup {
      flex: none;
      max-width: 35%;
    }
    #routes bino-menu {
      flex: 1;
      min-width: 0;
    }
    #routes #view {
      flex: none;
    }
    #top bino-filters {
      max-height: 40vh;
      overflow: hidden auto;
      padding: 8px 16px;
      border-top: 1px solid var(--bino-shell-line);
    }
    #foot {
      grid-area: foot;
      display: flex;
      gap: 4px 24px;
      align-items: center;
      padding: 9px 20px calc(9px + env(safe-area-inset-bottom, 0px));
      border-top: 1px solid var(--bino-shell-line);
      font-size: 13px;
      color: var(--bino-shell-muted);
    }
    #foot bino-markup {
      flex: 1;
      min-width: 0;
    }
    #foot #read-at {
      flex: none;
      margin-left: auto;
    }
    #open-filters {
      position: relative;
    }
    #open-filters button {
      position: relative;
      width: 40px;
    }
    #open-filters .count {
      position: absolute;
      top: 1px;
      right: 0;
      min-width: 16px;
      padding: 0 4px;
      border-radius: 99px;
      background: var(--bino-shell-accent);
      color: var(--bino-shell-on-accent);
      font-size: 11px;
      line-height: 16px;
      text-align: center;
    }
    #bar {
      grid-area: bar;
      z-index: 1;
      display: flex;
      gap: 6px 10px;
      align-items: center;
      min-height: 52px;
      padding: calc(8px + env(safe-area-inset-top, 0px)) 16px 8px;
      border-bottom: 1px solid var(--bino-shell-line);
    }
    h1 {
      flex: none;
      max-width: 50%;
      margin: 0;
      overflow: hidden;
      font-size: 17px;
      line-height: 1.3;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    :host(:not([narrow])) h1:has(~ #view) {
      max-width: 40%;
    }
    h1:focus-visible {
      outline-offset: -2px;
    }
    #content {
      grid-area: content;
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
    @media screen {
      #outlet.paged { /* a message and the report share the height */
        display: flex;
        flex-direction: column;
      }
    }
    #frame {
      position: absolute;
      inset: 0;
      overflow: hidden;
      background: var(--bino-shell-canvas);
    }
    #frame:not(.shown) {
      opacity: 0;
      pointer-events: none;
      transition: opacity var(--bino-transition-fast);
    }
    #frame > div {
      position: absolute;
      background: var(--bino-surface);
      box-shadow: 0 10px 28px rgb(17 22 26 / 0.16);
    }
    #progress {
      position: absolute;
      top: 0;
      left: 0;
      right: 0;
      height: 3px;
      overflow: hidden;
    }
    #progress::before {
      content: '';
      display: block;
      width: 38%;
      height: 100%;
      border-radius: 3px;
      background: var(--bino-shell-accent);
      animation: progress 1s ease-in-out infinite;
    }
    @keyframes progress {
      from { transform: translateX(-100%); }
      to { transform: translateX(270%); }
    }
    @media (prefers-reduced-motion: reduce) {
      #progress::before {
        width: 100%;
        animation: none;
      }
    }
    #pager {
      position: absolute;
      bottom: calc(14px + env(safe-area-inset-bottom, 0px));
      left: 50%;
      z-index: 10;
      padding: 4px;
      border: 1px solid var(--bino-shell-line);
      border-radius: 14px;
      box-shadow: 0 8px 26px rgb(0 0 0 / 0.2);
      transform: translateX(-50%);
    }
    #view {
      flex: 0 1000 auto; /* its texts go before a chip does */
      min-width: 84px;
      margin-left: auto;
    }
    bino-status {
      grid-area: content;
      place-self: start center;
      z-index: 12;
      margin-top: 16px;
      max-width: min(520px, 92%);
    }
    #scrim {
      position: fixed;
      inset: 0;
      z-index: 10;
      background: rgb(10 13 15 / 0.5);
      opacity: 0;
      pointer-events: none;
      transition: opacity var(--bino-shell-glide);
    }
    :host([narrow][sheet-open]) #scrim {
      opacity: 1;
      pointer-events: auto;
    }
    :host([narrow]) #side {
      position: fixed;
      inset: 0 auto 0 0;
      z-index: 11;
      width: min(300px, 86%);
      visibility: hidden;
      transform: translateX(-102%);
      transition: transform var(--bino-shell-glide), visibility var(--bino-shell-glide);
    }
    :host([narrow][sheet-open]) #side {
      visibility: visible;
      transform: none;
      transition-property: transform; /* else it cannot take the focus yet */
    }
    /* The sheet covers the place above. */
    :host([narrow][sheet-open]) bino-status {
      place-self: end center;
      margin-bottom: calc(16px + env(safe-area-inset-bottom, 0px));
    }
    :host([narrow]) #bar {
      flex-wrap: wrap;
      padding-left: calc(8px + env(safe-area-inset-left, 0px));
      padding-right: 12px;
    }
    :host([narrow]) h1 {
      flex: 1;
      max-width: none;
    }
    :host([narrow]) bino-chips:not([hidden]) {
      flex: 0 0 100%;
      padding-left: 4px;
    }
    @media print {
      #side,
      #bar,
      #top,
      #foot,
      #frame,
      #progress,
      #pager,
      #scrim,
      bino-status {
        display: none !important;
      }
    }
  `];constructor(){super(),this._mq=window.matchMedia("(min-width: 1024px)"),this._syncMode(),this.chromeless=!1,this._path=N,this._query=window.location.search,this._epoch=0,this._loading=!1,this._busy=!1,this._covered=!1,this._emptyPage={},this._loadingText="",this._late=!1,this._timers=[],this._load=null,this._next=null,this._view=oi&&/^(fluent|paged)$/.exec(ai(si))?.[0]||O.shell?.view,this._pages=null,this._nextPages=null}render(){var e=ue(this._path),t=Yt(D,this._query,Ae,y),i=t.some(function(E){return E.changes}),n=new Set(t.map(function(E){return E.param})).size,s=e?e.title:y.notFoundTitle,o=this.narrow&&this.sheetOpen,d=this._pages?.count||0,l=oi&&d>1?p`
      <bino-view-switch id="view" .view=${this._view} .small=${this.narrow} .texts=${y}></bino-view-switch>`:"",b=O.shell?.header||Hi(O.shell?.title||""),f=O.shell?.footer,_=this._loading&&e!==ue(N),c=p`
      <bino-filters ?hidden=${this.folded||!D.length} .row=${this.topbar} .params=${D} .query=${this._query}
        .pageQuery=${new URL(this._shownURL||pi,window.location.origin).search} .invalid=${de} .fixed=${Ae}
        .canReset=${i} .epoch=${this._epoch} .texts=${y}></bino-filters>`,k=p`
      <p id="read-at" ?hidden=${this.folded||!pe}>${pe?p`${y.readAt} <time datetime=${pe}>${new Date(pe).toLocaleString(y.locale,{dateStyle:"medium",timeStyle:"short"})}</time>`:""}</p>`,$=this.topbar?p`
      <header id="top">
        <h1 class="hidden-text" tabindex="-1">${s}</h1>
        <div id="routes">
          <bino-markup place="header" line .markup=${b}></bino-markup>
          <bino-menu tabs .entries=${We} .current=${e} .loading=${_} .query=${this._query} .texts=${y}></bino-menu>
          ${l}
        </div>
        ${c}
      </header>`:p`
      <aside id="side" aria-label=${y.sidebar} role=${this.narrow?"dialog":S} aria-modal=${this.narrow?"true":S}
        ?inert=${this.narrow&&!this.sheetOpen}>
        <div id="head">
          <bino-markup place="header" ?hidden=${this.folded} .markup=${b}></bino-markup>
          <button id="fold" type="button" class="icon-button" ?hidden=${this.narrow}
            aria-controls="side" aria-expanded=${this.folded?"false":"true"} title=${this.folded?y.unfold:y.fold}
            aria-label=${this.folded?y.unfold:y.fold} @click=${()=>this._setFolded(!this.folded)}>${L.sidebar}</button>
          <button id="close" type="button" class="icon-button" ?hidden=${!this.narrow} aria-label=${y.close} @click=${this._closeSheet}>${L.close}</button>
        </div>
        <div id="middle">
          <bino-menu .entries=${We} .current=${e} .loading=${_} .query=${this._query}
            .folded=${this.folded} .texts=${y}></bino-menu>
          ${c}
          <div id="open-filters" ?hidden=${!this.folded||!D.length}>
            <button type="button" class="icon-button" title=${y.openFilters(0)} aria-label=${y.openFilters(n)}
              @click=${this._openFilters}>${L.filter}${n?p`<span class="count">${n}</span>`:""}</button>
          </div>
          ${k}
        </div>
        <bino-markup id="footer" ?hidden=${this.folded||!f} .markup=${f}></bino-markup>
      </aside>
      <header id="bar" ?inert=${o}>
        <button id="open-sheet" type="button" class="icon-button" ?hidden=${!this.narrow} aria-haspopup="dialog" aria-controls="side"
          aria-expanded=${this.sheetOpen?"true":"false"} aria-label=${y.openSheet} @click=${this._openSheet}>${L.menu}</button>
        <h1 tabindex="-1">${s}</h1>
        ${this.narrow?l:""}
        <bino-chips ?hidden=${!t.length} .chips=${t} .texts=${y}></bino-chips>
        ${this.narrow?"":l}
      </header>`;return p`
      ${$}
      <main id="content" ?inert=${o}>
        <div id="outlet" aria-busy=${this._loading?"true":"false"} ?inert=${this._covered}><slot></slot></div>
        <div id="frame" class=${this._covered?"shown":""} aria-hidden="true"><div style=${Fe(this._emptyPage)}></div></div>
        ${this._busy?p`<div id="progress" aria-hidden="true"></div>`:""}
        ${this._pages?.paged?p`
          <bino-pager id="pager" .at=${this._pages.at} .count=${d} .locked=${this._covered} .texts=${y}></bino-pager>`:""}
      </main>
      ${this.topbar&&(f||pe)?p`
        <footer id="foot">
          <bino-markup id="footer" line ?hidden=${!f} .markup=${f}></bino-markup>
          ${k}
        </footer>`:""}
      <bino-status ?shown=${!!this._loadingText} .text=${this._loadingText} .late=${this._late} .texts=${y}></bino-status>
      <div id="scrim" @click=${this._closeSheet}></div>
    `}firstUpdated(){this._outlet=this.renderRoot.getElementById("outlet"),this._fit=Ht(this._outlet),this._notPrinted=document.createElement("div"),this._notPrinted.className="bino-not-printed",this.prepend(this._notPrinted),this._pageIsShown(),this._mq.addEventListener("change",this._syncMode.bind(this)),document.addEventListener("keydown",this._onKeydown.bind(this)),this.addEventListener("bino-change",this._onChange.bind(this)),this.addEventListener("bino-reset",this._onReset.bind(this)),this.addEventListener("bino-cancel",this._cancelLoad.bind(this)),this.addEventListener("bino-turn",e=>this._turn(e.detail)),this.addEventListener("bino-view",e=>this._setView(e.detail)),this._outlet.addEventListener("touchstart",this._onTouchStart.bind(this),{passive:!0}),this._outlet.addEventListener("touchend",this._onTouchEnd.bind(this),{passive:!0}),this._initContent()}_pageIsShown(){this._shownURL=Q(),this._shownEntry=history.state,this._path=N,this._query=window.location.search,this._loading=!1,this.chromeless=!We.length&&!D.length,this.requestUpdate()}_syncMode(){this.narrow=!this._mq.matches,this.sheetOpen=!1,this.topbar=!this.narrow&&O.shell?.layout==="topbar",this.folded=!this.narrow&&!this.topbar&&!!ai(ni)}_setFolded(e){this.folded=e,li(ni,e?"1":"")}async _openFilters(){this._setFolded(!1),await this.updateComplete,this.renderRoot.getElementById("fold").focus()}async _openSheet(){this.sheetOpen=!0,await this.updateComplete,this.renderRoot.getElementById("close").focus()}async _closeSheet(){this.sheetOpen&&(this.sheetOpen=!1,await this.updateComplete,this.renderRoot.getElementById("open-sheet").focus())}_onKeydown(e){e.key==="Escape"&&this._closeSheet();var t=Ui[e.key];!t||!this._pages?.paged||this.sheetOpen||e.defaultPrevented||e.ctrlKey||e.metaKey||e.altKey||e.shiftKey||di(e)||(e.preventDefault(),this._turn(t,e.repeat))}_onTouchStart(e){var t=e.touches.length===1&&!(window.visualViewport?.scale>1.05)&&!di(e);this._touch=t?{x:e.touches[0].clientX,y:e.touches[0].clientY}:null}_onTouchEnd(e){if(this._touch){var t=e.changedTouches[0].clientX-this._touch.x,i=e.changedTouches[0].clientY-this._touch.y;this._touch=null,Math.abs(t)>=50&&Math.abs(t)>2*Math.abs(i)&&this._turn(t<0?1:-1)}}_turn(e,t){var i=this._pages;if(!(!i?.paged||this._covered)){var n=Math.max(0,Math.min(i.count-1,i.at+e));if(n!==i.at&&(i.show(n),this.requestUpdate(),!this._load?.isBack)){var s=Q()+_e(n);t?history.replaceState(history.state,"",s):(history.pushState(history.state+1,"",s),this._shownEntry=history.state)}}}_setView(e){this._view=e,li(si,e),this._nextPages?.setPaged(e==="paged");var t=this._pages;e==="paged"&&(t.at=t.mostIn(this._outlet.getBoundingClientRect())),t.setPaged(e==="paged"),this._showPages(t),t.paged||this._scrollToPage(t.at),this._syncAddress(),t.drawRest()}_showPages(e){this._pages=e,this._outlet.classList.toggle("paged",!!e?.paged),this._fit.rebind(),this._updateNotPrinted(),this.requestUpdate()}_updateNotPrinted(){var e=this._pages?.waiting;this._notPrinted.textContent=e?y.notPrinted(e,this._pages.count):""}_syncAddress(){var e=this._pages;if(!(!e||this._view!=="paged"||this._load?.isBack)){var t=window.location.hash;(/^#page=/.test(t)?t!==_e(e.at):e.pageOf(t)!==e.at)&&history.replaceState(history.state,"",Q()+_e(e.at))}}_scrollToPage(e){var t=this._pages.element(e);if(t){var i=parseFloat(getComputedStyle(this._pages.report).paddingTop);this._outlet.scrollTop+=t.getBoundingClientRect().top-this._outlet.getBoundingClientRect().top-i}}_initContent(){if(this._started=Nt(),O.error){this._showPageError(O.error);return}if(je&&je.length>0){document.readyState==="loading"?document.addEventListener("DOMContentLoaded",this._showMissingParamsMessage.bind(this)):this._showMissingParamsMessage();return}this._started=this._started.then(this._injectInitialContent.bind(this))}_injectInitialContent(){if(Ve){var e=hi(Ve);Ve=null;var t=window.location.hash,i=this._takePages(e);i.at=i.pageOf(t),i.setPaged(this._view==="paged"),this._shownReport().replaceWith(e),this._showPages(i),this._load||this._syncAddress(),i.paged?i.drawRest():t&&ie(e).then(()=>{i===this._pages&&!i.paged&&!this._outlet.scrollTop&&this._scrollToPage(i.at)})}}_takePages(e){return new Ne(e,this._updateNotPrinted.bind(this))}_addBanner(e){var t=document.createElement("div");return t.className="bino-missing-params-banner",t.setAttribute("role","alert"),qe(p`
      <div class="bino-missing-icon">⚠</div>
      <div class="bino-missing-text">${e}</div>`,t),this.prepend(t),this._outlet.scrollTop=0,t}_removeBanners(){this.querySelectorAll(".bino-missing-params-banner").forEach(function(e){e.remove()})}_clearPage(){this.querySelectorAll("bn-context").forEach(function(e){e.remove()}),this._removeBanners(),this._pages?.stop(),this._showPages(null)}_showMissingParamsMessage(){this._clearPage(),this._addBanner(p`
      <strong>${de.length?y.refusedTitle(de.length):y.missingTitle}</strong>
      ${de.map(function(e){var t=D.find(function(i){return i.name===e.name});return p`<p>${y.refused(we(t),e.value)} ${e.reason}</p>`})}
      ${je.length>de.length?p`<p>${y.fillIn[0]} <span class="required">*</span> ${y.fillIn[1]}</p>`:""}`)}_showPageError(e){this._clearPage(),this._addBanner(p`
      ${e.status===404?p`<strong>${y.notFoundTitle}</strong><p>${y.notFound} ${y.chooseInMenu}</p>`:p`<strong>${y.failedTitle}</strong><p>${y.failed} ${y.tryLater}</p>`}
      <p>${y.errorID(e.id)}</p>`)}_onChange(e){this._apply(e.detail.changes,e.detail.wait)}_onReset(){this._epoch++,this._apply(Qt(D,Ae),0)}async _apply(e,t){var i=xe(D.flatMap(z),this._query,e),n=mt(N,i),s=document.activeElement!==document.body;if(this._path!==N){this._query=i;var o=new URL(this._load.url,window.location.origin),d=ue(this._path)?.params||[];i=xe(d,o.search,e),i!==K(o.search,d)&&this._loadContent(mt(o.pathname,i),!0,t)}else D.some(function(l){return!Ae[l.name]&&He(l,i)})?(this._stopLoad(),this._endFeedback(),this._loading=!1,this._path=N,this._query=i):n===this._shownURL&&!O.error?(this._load&&this._cancelLoad(),this._query=i):n!==this._load?.url&&this._loadContent(n,!0,t);await this.updateComplete,await Promise.all(Array.from(this.renderRoot.querySelectorAll("bino-chips, bino-filters"),function(l){return l.updateComplete})),s&&document.activeElement===document.body&&this._focusStart()}_follow(e,t,i){if(this._closeSheet(),e!==ue(N)){var n=new URLSearchParams(t),s=D.map(z).filter(function(l){return n.has(l[0])||n.has(l[1])}).flat(),o=(e.params||[]).filter(function(l){return!n.has(l)&&!s.includes(l)});t=[K(this._query,o),n.toString()].filter(Boolean).join("&")}var d=mt(e.path,t.replace(/^\?/,""));i&&d===this._shownURL&&!this._load&&!O.error?window.location.hash=i:this._navigateTo(d,i)}_navigateTo(e,t){this._loadContent(e,!0,void 0,t)}async _loadContent(e,t,i,n=""){this._load||(this._focused=Ue()),this._stopLoad();var s=new AbortController;this._load={stop:s,url:e,isBack:!t};var o=ke(e)===ke(N);this._showTarget(e,o),this._startFeedback(e,o);var d=this,l=function(){return n||(o&&d._pages?.paged?_e(d._pages.at):"")},b=function(_){return _.pageOf(t?l():window.location.hash)};try{if(i&&await gt(i),s.signal.aborted)return;if(O.error){this._loadWhole(e,t,n);return}var f=await this._fetchPage(e,s.signal,!0);if(s.signal.aborted)return;if(f.config.version!==O.version){this._loadWhole(e,t,l());return}if(f.report&&(await Ii(f.report,s.signal),await this._drawHidden(f.report,b,s.signal),s.signal.aborted))return}catch(_){if(s.signal.aborted)return;console.error("bino: navigation failed",_),this._cancelLoad(),this._showLoadError(_);return}je=f.config.missingParams||[],de=f.config.invalidParams||[],Ae=f.config.fixedParams||{},D=f.config.queryParams||[],N=f.config.currentPath||N,pe=f.config.readAt,document.documentElement.lang=f.language,y=nt(f.language),f.report?(this._shownReport()||this._closeSheet(),n=t?l():window.location.hash,this._swap(o&&t),!this._pages.paged&&n&&this._scrollToPage(this._pages.at)):(n="",this._showMissingParamsMessage()),t&&e!==Q()&&history.pushState(history.state+1,"",e+n),document.title=f.title,this._load=null,this._syncAddress(),this._endFeedback(),this._pageIsShown(),(i===void 0||!o)&&this._epoch++,this._restoreFocus()}_loadWhole(e,t,i){var n=this;this._load.stop.signal.addEventListener("abort",function(){window.stop()}),window.addEventListener("pagehide",function(){n._load=null,n._giveUp()},{once:!0}),t&&e!==Q()?window.location.assign(e+i):window.location.reload()}async _fetchPage(e,t,i){var{response:n,text:s}=await ui(e,t),o=n.headers.get("Retry-After");if(i&&n.status===503&&o&&o<=30)return await gt(o*1e3),this._fetchPage(e,t,!1);if(n.status===429)throw Se(y.tooMany,o>0?y.tryIn(o):y.tryLater);var d=new DOMParser().parseFromString(s,"text/html"),l=d.getElementById("bino-serve-config")?.textContent||"",b=l.match(/window\.__binoServeConfig\s*=\s*(\{[\s\S]*\})\s*;?\s*$/);if(!b)throw Se(n.ok?y.noReportPage:y.status(n.status));var f=JSON.parse(b[1]);if(f.error)throw f.error.status===404?Se(y.notFound,y.chooseInMenu,f.error.id):Se(y.failed,y.tryLater,f.error.id);return{config:f,title:d.title,language:d.documentElement.lang,report:hi(f.initialContextBase64)}}_shownReport(){return this.querySelector("bn-context:not(.bino-next, .bino-old)")}async _drawHidden(e,t,i){if(await Promise.race([this._started,gt(2e3)]),!i.aborted){Ve="";var n=this._shownReport();this._oldSeparator=n&&n.getAttribute("group-separator"),this._mustCover=!!n&&this._oldSeparator!==e.getAttribute("group-separator"),this._mustCover&&(this._covered=this._measurePage(),n.removeAttribute("group-separator")),this._pages?.stop();var s=this._nextPages=this._takePages(e);for(s.at=t(s),s.setPaged(this._view==="paged"),e.classList.add("bino-next"),e.inert=!0,this._next=e,this._paper=document.createElement("style"),this._paper.textContent=Array.from(document.querySelectorAll("style[data-bn-page-size]"),function(o){return o.textContent}).pop()||"",e.append(this._paper),this._notPrinted.after(e),this._fit.rebind(),await ie(e,i);s.paged&&s.at!==t(s)&&!i.aborted;)s.show(t(s)),await ie(e,i)}}_swap(e){var t=this._next,i=this._shownReport(),n=this._outlet,s=e?n.scrollTop:0,o=i&&i.getBoundingClientRect().top,d=this._pages?.paged&&i?.offsetHeight;if(this._next=null,this._paper.remove(),this._removeBanners(),t.classList.remove("bino-next"),t.inert=!1,i&&this._covered)i.remove();else if(i){i.classList.add("bino-old"),i.inert=!0;var l=this._fit;setTimeout(function(){i.remove(),l.rebind()},200)}if(this._showPages(this._nextPages),this._nextPages=null,this._pages.drawRest(),n.scrollTop=s,i){var b=o-n.getBoundingClientRect().top+n.scrollTop;i.style.top=b+"px",i.style.height=(d||Math.max(0,Math.max(t.offsetHeight,n.clientHeight)-b))+"px"}}_showTarget(e,t){this._path=t?N:ke(e),t&&(this._query=new URL(e,window.location.origin).search),this._loading=!0}_startFeedback(e,t){var i=this,n=ue(e)?.title;this._timers.forEach(clearTimeout),this._loadingText="",this._late=!1,this._mustCover=!1,this._timers=[setTimeout(function(){i._busy=!0,i._covered=(!t||i._mustCover)&&i._measurePage();var s=i._shownReport();s&&s.classList.toggle("bino-pale",!i._covered)},100),setTimeout(function(){i._loadingText=y.loading(n)},600),setTimeout(function(){i._late=!0},3e3)]}_endFeedback(){this._timers.forEach(clearTimeout),this._busy=!1,this._covered=!1,this._loadingText="",this._late=!1;var e=this._shownReport();e&&e.classList.remove("bino-pale")}_measurePage(){var e=this._pages?.paged?".bino-current":"bn-layout-page",t=Array.from(this.querySelectorAll("bn-context:not(.bino-next, .bino-old) > "+e),function(s){return s.getBoundingClientRect()}),i=this._outlet.getBoundingClientRect(),n=t.find(function(s){return s.bottom>i.top});return n?(this._emptyPage={top:t[0].top-i.top+this._outlet.scrollTop+"px",left:n.left-i.left+"px",width:n.width+"px",height:n.height+"px"},!0):!1}_stopLoad(){if(this._load&&(this._load.stop.abort(),this._load=null,this._next)){this._next.remove(),this._next=null,this._nextPages.stop(),this._nextPages=null,this._pages?.drawRest();var e=this._shownReport();if(e){this._oldSeparator&&e.setAttribute("group-separator",this._oldSeparator);var t=document.createComment("");e.append(t),t.remove()}this._fit.rebind()}}async _giveUp(){if(this._stopLoad(),this._endFeedback(),this._path=N,this._query=new URL(this._shownURL,window.location.origin).search,this._loading=!1,this._mustCover){if(this._covered=this._measurePage(),await ie(this._shownReport()),this._load)return;this._covered=!1}this._restoreFocus()}async _restoreFocus(){await this.updateComplete,!(!ae()||document.activeElement!==document.body)&&(this._focused.focus({preventScroll:!0}),this._focused!==document.body&&document.activeElement===document.body&&this._focusStart())}_focusStart(){this.topbar&&this.renderRoot.querySelector("bino-menu").focusCurrent()||this.renderRoot.querySelector(this.sheetOpen?"#close":"h1").focus({preventScroll:!0})}_cancelLoad(){if(this._giveUp(),this._shownURL!==Q()){var e=this._shownEntry-history.state;e?history.go(e):history.replaceState(history.state,"",this._shownURL)}}_onPopState(){if(this._shownURL!==Q()){this._loadContent(Q(),!1);return}history.state===null&&history.replaceState(this._shownEntry+1,"");var e=history.state!==this._shownEntry;this._shownEntry=history.state,this._load?.isBack&&this._giveUp(),e&&this._showPlace(window.location.hash),this._syncAddress()}_showPlace(e){var t=this._pages;t&&(t.paged?(t.show(t.pageOf(e)),this.requestUpdate()):/^#page=/.test(e)&&this._scrollToPage(t.pageOf(e)))}_showLoadError(e){this._loadError&&this._loadError.remove(),this._loadError=this._addBanner(p`
      <strong>${y.loadFailedTitle}</strong>
      <p>${e.message} ${e.help||y.tryAgain}</p>
      ${e.id?p`<p>${y.errorID(e.id)}</p>`:""}
      <p>${y.notChanged}</p>`)}};customElements.define("bino-serve-shell",bt);document.addEventListener("click",function(r){if(!(r.defaultPrevented||r.button||r.metaKey||r.ctrlKey||r.shiftKey||r.altKey)){var e=r.composedPath().find(function(o){return o.matches?.("a[href]")});if(!(!e||(e.getAttribute("target")||"_self")!=="_self")){var t=e.getAttribute("href");if(!(!t||t.startsWith("http")||t.startsWith("//")||t.startsWith("#"))){var i=new URL(t,window.location.origin),n=ue(i.pathname),s=document.querySelector("bino-serve-shell");n&&s&&(r.preventDefault(),s._follow(n,i.search,i.hash))}}}});window.addEventListener("popstate",function(){var r=document.querySelector("bino-serve-shell");r&&r._onPopState()});O.error||history.replaceState(history.state||0,"",pi+window.location.hash);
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
lit-html/directives/unsafe-html.js:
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
