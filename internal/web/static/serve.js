var Me=globalThis,Le=Me.ShadowRoot&&(Me.ShadyCSS===void 0||Me.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,Qe=Symbol(),St=new WeakMap,fe=class{constructor(e,t,i){if(this._$cssResult$=!0,i!==Qe)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(Le&&e===void 0){let i=t!==void 0&&t.length===1;i&&(e=St.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),i&&St.set(t,e))}return e}toString(){return this.cssText}},kt=n=>new fe(typeof n=="string"?n:n+"",void 0,Qe),L=(n,...e)=>{let t=n.length===1?n[0]:e.reduce((i,r,s)=>i+(o=>{if(o._$cssResult$===!0)return o.cssText;if(typeof o=="number")return o;throw Error("Value passed to 'css' function must be a 'css' function result: "+o+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(r)+n[s+1],n[0]);return new fe(t,n,Qe)},Et=(n,e)=>{if(Le)n.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let i=document.createElement("style"),r=Me.litNonce;r!==void 0&&i.setAttribute("nonce",r),i.textContent=t.cssText,n.appendChild(i)}},Xe=Le?n=>n:n=>n instanceof CSSStyleSheet?(e=>{let t="";for(let i of e.cssRules)t+=i.cssText;return kt(t)})(n):n;var{is:_i,defineProperty:xi,getOwnPropertyDescriptor:wi,getOwnPropertyNames:yi,getOwnPropertySymbols:$i,getPrototypeOf:Ai}=Object,Ce=globalThis,Tt=Ce.trustedTypes,Si=Tt?Tt.emptyScript:"",ki=Ce.reactiveElementPolyfillSupport,me=(n,e)=>n,Ze={toAttribute(n,e){switch(e){case Boolean:n=n?Si:null;break;case Object:case Array:n=n==null?n:JSON.stringify(n)}return n},fromAttribute(n,e){let t=n;switch(e){case Boolean:t=n!==null;break;case Number:t=n===null?null:Number(n);break;case Object:case Array:try{t=JSON.parse(n)}catch{t=null}}return t}},Rt=(n,e)=>!_i(n,e),Pt={attribute:!0,type:String,converter:Ze,reflect:!1,useDefault:!1,hasChanged:Rt};Symbol.metadata??=Symbol("metadata"),Ce.litPropertyMetadata??=new WeakMap;var V=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=Pt){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let i=Symbol(),r=this.getPropertyDescriptor(e,i,t);r!==void 0&&xi(this.prototype,e,r)}}static getPropertyDescriptor(e,t,i){let{get:r,set:s}=wi(this.prototype,e)??{get(){return this[t]},set(o){this[t]=o}};return{get:r,set(o){let u=r?.call(this);s?.call(this,o),this.requestUpdate(e,u,i)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??Pt}static _$Ei(){if(this.hasOwnProperty(me("elementProperties")))return;let e=Ai(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(me("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(me("properties"))){let t=this.properties,i=[...yi(t),...$i(t)];for(let r of i)this.createProperty(r,t[r])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[i,r]of t)this.elementProperties.set(i,r)}this._$Eh=new Map;for(let[t,i]of this.elementProperties){let r=this._$Eu(t,i);r!==void 0&&this._$Eh.set(r,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let i=new Set(e.flat(1/0).reverse());for(let r of i)t.unshift(Xe(r))}else e!==void 0&&t.push(Xe(e));return t}static _$Eu(e,t){let i=t.attribute;return i===!1?void 0:typeof i=="string"?i:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let i of t.keys())this.hasOwnProperty(i)&&(e.set(i,this[i]),delete this[i]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return Et(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,i){this._$AK(e,i)}_$ET(e,t){let i=this.constructor.elementProperties.get(e),r=this.constructor._$Eu(e,i);if(r!==void 0&&i.reflect===!0){let s=(i.converter?.toAttribute!==void 0?i.converter:Ze).toAttribute(t,i.type);this._$Em=e,s==null?this.removeAttribute(r):this.setAttribute(r,s),this._$Em=null}}_$AK(e,t){let i=this.constructor,r=i._$Eh.get(e);if(r!==void 0&&this._$Em!==r){let s=i.getPropertyOptions(r),o=typeof s.converter=="function"?{fromAttribute:s.converter}:s.converter?.fromAttribute!==void 0?s.converter:Ze;this._$Em=r;let u=o.fromAttribute(t,s.type);this[r]=u??this._$Ej?.get(r)??u,this._$Em=null}}requestUpdate(e,t,i,r=!1,s){if(e!==void 0){let o=this.constructor;if(r===!1&&(s=this[e]),i??=o.getPropertyOptions(e),!((i.hasChanged??Rt)(s,t)||i.useDefault&&i.reflect&&s===this._$Ej?.get(e)&&!this.hasAttribute(o._$Eu(e,i))))return;this.C(e,t,i)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:i,reflect:r,wrapped:s},o){i&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,o??t??this[e]),s!==!0||o!==void 0)||(this._$AL.has(e)||(this.hasUpdated||i||(t=void 0),this._$AL.set(e,t)),r===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[r,s]of this._$Ep)this[r]=s;this._$Ep=void 0}let i=this.constructor.elementProperties;if(i.size>0)for(let[r,s]of i){let{wrapped:o}=s,u=this[r];o!==!0||this._$AL.has(r)||u===void 0||this.C(r,void 0,s,u)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(i=>i.hostUpdate?.()),this.update(t)):this._$EM()}catch(i){throw e=!1,this._$EM(),i}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};V.elementStyles=[],V.shadowRootOptions={mode:"open"},V[me("elementProperties")]=new Map,V[me("finalized")]=new Map,ki?.({ReactiveElement:V}),(Ce.reactiveElementVersions??=[]).push("2.1.2");var et=globalThis,Mt=n=>n,Oe=et.trustedTypes,Lt=Oe?Oe.createPolicy("lit-html",{createHTML:n=>n}):void 0,tt="$lit$",K=`lit$${Math.random().toFixed(9).slice(2)}$`,it="?"+K,Ei=`<${it}>`,Z=document,be=()=>Z.createComment(""),ve=n=>n===null||typeof n!="object"&&typeof n!="function",nt=Array.isArray,Nt=n=>nt(n)||typeof n?.[Symbol.iterator]=="function",Je=`[ 	
\f\r]`,ge=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,Ct=/-->/g,Ot=/>/g,Q=RegExp(`>|${Je}(?:([^\\s"'>=/]+)(${Je}*=${Je}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),qt=/'/g,Bt=/"/g,Ut=/^(?:script|style|textarea|title)$/i,rt=n=>(e,...t)=>({_$litType$:n,strings:e,values:t}),d=rt(1),F=rt(2),Ji=rt(3),B=Symbol.for("lit-noChange"),S=Symbol.for("lit-nothing"),Ft=new WeakMap,X=Z.createTreeWalker(Z,129);function Ht(n,e){if(!nt(n)||!n.hasOwnProperty("raw"))throw Error("invalid template strings array");return Lt!==void 0?Lt.createHTML(e):e}var It=(n,e)=>{let t=n.length-1,i=[],r,s=e===2?"<svg>":e===3?"<math>":"",o=ge;for(let u=0;u<t;u++){let a=n[u],m,b,f=-1,c=0;for(;c<a.length&&(o.lastIndex=c,b=o.exec(a),b!==null);)c=o.lastIndex,o===ge?b[1]==="!--"?o=Ct:b[1]!==void 0?o=Ot:b[2]!==void 0?(Ut.test(b[2])&&(r=RegExp("</"+b[2],"g")),o=Q):b[3]!==void 0&&(o=Q):o===Q?b[0]===">"?(o=r??ge,f=-1):b[1]===void 0?f=-2:(f=o.lastIndex-b[2].length,m=b[1],o=b[3]===void 0?Q:b[3]==='"'?Bt:qt):o===Bt||o===qt?o=Q:o===Ct||o===Ot?o=ge:(o=Q,r=void 0);let k=o===Q&&n[u+1].startsWith("/>")?" ":"";s+=o===ge?a+Ei:f>=0?(i.push(m),a.slice(0,f)+tt+a.slice(f)+K+k):a+K+(f===-2?u:k)}return[Ht(n,s+(n[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),i]},_e=class n{constructor({strings:e,_$litType$:t},i){let r;this.parts=[];let s=0,o=0,u=e.length-1,a=this.parts,[m,b]=It(e,t);if(this.el=n.createElement(m,i),X.currentNode=this.el.content,t===2||t===3){let f=this.el.content.firstChild;f.replaceWith(...f.childNodes)}for(;(r=X.nextNode())!==null&&a.length<u;){if(r.nodeType===1){if(r.hasAttributes())for(let f of r.getAttributeNames())if(f.endsWith(tt)){let c=b[o++],k=r.getAttribute(f).split(K),y=/([.?@])?(.*)/.exec(c);a.push({type:1,index:s,name:y[2],strings:k,ctor:y[1]==="."?Be:y[1]==="?"?Fe:y[1]==="@"?Ne:ee}),r.removeAttribute(f)}else f.startsWith(K)&&(a.push({type:6,index:s}),r.removeAttribute(f));if(Ut.test(r.tagName)){let f=r.textContent.split(K),c=f.length-1;if(c>0){r.textContent=Oe?Oe.emptyScript:"";for(let k=0;k<c;k++)r.append(f[k],be()),X.nextNode(),a.push({type:2,index:++s});r.append(f[c],be())}}}else if(r.nodeType===8)if(r.data===it)a.push({type:2,index:s});else{let f=-1;for(;(f=r.data.indexOf(K,f+1))!==-1;)a.push({type:7,index:s}),f+=K.length-1}s++}}static createElement(e,t){let i=Z.createElement("template");return i.innerHTML=e,i}};function J(n,e,t=n,i){if(e===B)return e;let r=i!==void 0?t._$Co?.[i]:t._$Cl,s=ve(e)?void 0:e._$litDirective$;return r?.constructor!==s&&(r?._$AO?.(!1),s===void 0?r=void 0:(r=new s(n),r._$AT(n,t,i)),i!==void 0?(t._$Co??=[])[i]=r:t._$Cl=r),r!==void 0&&(e=J(n,r._$AS(n,e.values),r,i)),e}var qe=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:i}=this._$AD,r=(e?.creationScope??Z).importNode(t,!0);X.currentNode=r;let s=X.nextNode(),o=0,u=0,a=i[0];for(;a!==void 0;){if(o===a.index){let m;a.type===2?m=new re(s,s.nextSibling,this,e):a.type===1?m=new a.ctor(s,a.name,a.strings,this,e):a.type===6&&(m=new Ue(s,this,e)),this._$AV.push(m),a=i[++u]}o!==a?.index&&(s=X.nextNode(),o++)}return X.currentNode=Z,r}p(e){let t=0;for(let i of this._$AV)i!==void 0&&(i.strings!==void 0?(i._$AI(e,i,t),t+=i.strings.length-2):i._$AI(e[t])),t++}},re=class n{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,i,r){this.type=2,this._$AH=S,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=i,this.options=r,this._$Cv=r?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=J(this,e,t),ve(e)?e===S||e==null||e===""?(this._$AH!==S&&this._$AR(),this._$AH=S):e!==this._$AH&&e!==B&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):Nt(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==S&&ve(this._$AH)?this._$AA.nextSibling.data=e:this.T(Z.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:i}=e,r=typeof i=="number"?this._$AC(e):(i.el===void 0&&(i.el=_e.createElement(Ht(i.h,i.h[0]),this.options)),i);if(this._$AH?._$AD===r)this._$AH.p(t);else{let s=new qe(r,this),o=s.u(this.options);s.p(t),this.T(o),this._$AH=s}}_$AC(e){let t=Ft.get(e.strings);return t===void 0&&Ft.set(e.strings,t=new _e(e)),t}k(e){nt(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,i,r=0;for(let s of e)r===t.length?t.push(i=new n(this.O(be()),this.O(be()),this,this.options)):i=t[r],i._$AI(s),r++;r<t.length&&(this._$AR(i&&i._$AB.nextSibling,r),t.length=r)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let i=Mt(e).nextSibling;Mt(e).remove(),e=i}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},ee=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,i,r,s){this.type=1,this._$AH=S,this._$AN=void 0,this.element=e,this.name=t,this._$AM=r,this.options=s,i.length>2||i[0]!==""||i[1]!==""?(this._$AH=Array(i.length-1).fill(new String),this.strings=i):this._$AH=S}_$AI(e,t=this,i,r){let s=this.strings,o=!1;if(s===void 0)e=J(this,e,t,0),o=!ve(e)||e!==this._$AH&&e!==B,o&&(this._$AH=e);else{let u=e,a,m;for(e=s[0],a=0;a<s.length-1;a++)m=J(this,u[i+a],t,a),m===B&&(m=this._$AH[a]),o||=!ve(m)||m!==this._$AH[a],m===S?e=S:e!==S&&(e+=(m??"")+s[a+1]),this._$AH[a]=m}o&&!r&&this.j(e)}j(e){e===S?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},Be=class extends ee{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===S?void 0:e}},Fe=class extends ee{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==S)}},Ne=class extends ee{constructor(e,t,i,r,s){super(e,t,i,r,s),this.type=5}_$AI(e,t=this){if((e=J(this,e,t,0)??S)===B)return;let i=this._$AH,r=e===S&&i!==S||e.capture!==i.capture||e.once!==i.once||e.passive!==i.passive,s=e!==S&&(i===S||r);r&&this.element.removeEventListener(this.name,this,i),s&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},Ue=class{constructor(e,t,i){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=i}get _$AU(){return this._$AM._$AU}_$AI(e){J(this,e)}},Dt={M:tt,P:K,A:it,C:1,L:It,R:qe,D:Nt,V:J,I:re,H:ee,N:Fe,U:Ne,B:Be,F:Ue},Ti=et.litHtmlPolyfillSupport;Ti?.(_e,re),(et.litHtmlVersions??=[]).push("3.3.2");var He=(n,e,t)=>{let i=t?.renderBefore??e,r=i._$litPart$;if(r===void 0){let s=t?.renderBefore??null;i._$litPart$=r=new re(e.insertBefore(be(),s),s,void 0,t??{})}return r._$AI(n),r};var st=globalThis,M=class extends V{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=He(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return B}};M._$litElement$=!0,M.finalized=!0,st.litElementHydrateSupport?.({LitElement:M});var Pi=st.litElementPolyfillSupport;Pi?.({LitElement:M});(st.litElementVersions??=[]).push("4.2.2");var W={ATTRIBUTE:1,CHILD:2,PROPERTY:3,BOOLEAN_ATTRIBUTE:4,EVENT:5,ELEMENT:6},se=n=>(...e)=>({_$litDirective$:n,values:e}),G=class{constructor(e){}get _$AU(){return this._$AM._$AU}_$AT(e,t,i){this._$Ct=e,this._$AM=t,this._$Ci=i}_$AS(e,t){return this.update(e,t)}update(e,t){return this.render(...t)}};var zt="important",Ri=" !"+zt,Ie=se(class extends G{constructor(n){if(super(n),n.type!==W.ATTRIBUTE||n.name!=="style"||n.strings?.length>2)throw Error("The `styleMap` directive must be used in the `style` attribute and must be the only part in the attribute.")}render(n){return Object.keys(n).reduce((e,t)=>{let i=n[t];return i==null?e:e+`${t=t.includes("-")?t:t.replace(/(?:^(webkit|moz|ms|o)|)(?=[A-Z])/g,"-$&").toLowerCase()}:${i};`},"")}update(n,[e]){let{style:t}=n.element;if(this.ft===void 0)return this.ft=new Set(Object.keys(e)),this.render(e);for(let i of this.ft)e[i]==null&&(this.ft.delete(i),i.includes("-")?t.removeProperty(i):t[i]=null);for(let i in e){let r=e[i];if(r!=null){this.ft.add(i);let s=typeof r=="string"&&r.endsWith(Ri);i.includes("-")||s?t.setProperty(i,s?r.slice(0,-11):r,s?zt:""):t[i]=r}}return B}});var Mi=(function(){"use strict";let n=()=>{},e={morphStyle:"outerHTML",callbacks:{beforeNodeAdded:n,afterNodeAdded:n,beforeNodeMorphed:n,afterNodeMorphed:n,beforeNodeRemoved:n,afterNodeRemoved:n,beforeAttributeUpdated:n},head:{style:"merge",shouldPreserve:c=>c.getAttribute("im-preserve")==="true",shouldReAppend:c=>c.getAttribute("im-re-append")==="true",shouldRemove:n,afterHeadMorphed:n},restoreFocus:!0};function t(c,k,y={}){c=b(c);let P=f(k),T=m(c,P,y),A=r(T,()=>u(T,c,P,p=>p.morphStyle==="innerHTML"?(s(p,c,P),Array.from(c.childNodes)):i(p,c,P)));return T.pantry.remove(),A}function i(c,k,y){let P=f(k);return s(c,P,y,k,k.nextSibling),Array.from(P.childNodes)}function r(c,k){if(!c.config.restoreFocus)return k();let y=document.activeElement;if(!(y instanceof HTMLInputElement||y instanceof HTMLTextAreaElement))return k();let{id:P,selectionStart:T,selectionEnd:A}=y,p=k();return P&&P!==document.activeElement?.getAttribute("id")&&(y=c.target.querySelector(`[id="${P}"]`),y?.focus()),y&&!y.selectionEnd&&A&&y.setSelectionRange(T,A),p}let s=(function(){function c(l,h,v,_=null,w=null){h instanceof HTMLTemplateElement&&v instanceof HTMLTemplateElement&&(h=h.content,v=v.content),_||=h.firstChild;for(let $ of v.childNodes){if(_&&_!=w){let R=y(l,$,_,w);if(R){R!==_&&T(l,_,R),o(R,$,l),_=R.nextSibling;continue}}if($ instanceof Element){let R=$.getAttribute("id");if(l.persistentIds.has(R)){let H=A(h,R,_,l);o(H,$,l),_=H.nextSibling;continue}}let E=k(h,$,_,l);E&&(_=E.nextSibling)}for(;_&&_!=w;){let $=_;_=_.nextSibling,P(l,$)}}function k(l,h,v,_){if(_.callbacks.beforeNodeAdded(h)===!1)return null;if(_.idMap.has(h)){let w=document.createElement(h.tagName);return l.insertBefore(w,v),o(w,h,_),_.callbacks.afterNodeAdded(w),w}else{let w=document.importNode(h,!0);return l.insertBefore(w,v),_.callbacks.afterNodeAdded(w),w}}let y=(function(){function l(_,w,$,E){let R=null,H=w.nextSibling,At=0,z=$;for(;z&&z!=E;){if(v(z,w)){if(h(_,z,w))return z;R===null&&(_.idMap.has(z)||(R=z))}if(R===null&&H&&v(z,H)&&(At++,H=H.nextSibling,At>=2&&(R=void 0)),_.activeElementAndParents.includes(z))break;z=z.nextSibling}return R||null}function h(_,w,$){let E=_.idMap.get(w),R=_.idMap.get($);if(!R||!E)return!1;for(let H of E)if(R.has(H))return!0;return!1}function v(_,w){let $=_,E=w;return $.nodeType===E.nodeType&&$.tagName===E.tagName&&(!$.getAttribute?.("id")||$.getAttribute?.("id")===E.getAttribute?.("id"))}return l})();function P(l,h){if(l.idMap.has(h))g(l.pantry,h,null);else{if(l.callbacks.beforeNodeRemoved(h)===!1)return;h.parentNode?.removeChild(h),l.callbacks.afterNodeRemoved(h)}}function T(l,h,v){let _=h;for(;_&&_!==v;){let w=_;_=_.nextSibling,P(l,w)}return _}function A(l,h,v,_){let w=_.target.getAttribute?.("id")===h&&_.target||_.target.querySelector(`[id="${h}"]`)||_.pantry.querySelector(`[id="${h}"]`);return p(w,_),g(l,w,v),w}function p(l,h){let v=l.getAttribute("id");for(;l=l.parentNode;){let _=h.idMap.get(l);_&&(_.delete(v),_.size||h.idMap.delete(l))}}function g(l,h,v){if(l.moveBefore)try{l.moveBefore(h,v)}catch{l.insertBefore(h,v)}else l.insertBefore(h,v)}return c})(),o=(function(){function c(p,g,l){return l.ignoreActive&&p===document.activeElement?null:(l.callbacks.beforeNodeMorphed(p,g)===!1||(p instanceof HTMLHeadElement&&l.head.ignore||(p instanceof HTMLHeadElement&&l.head.style!=="morph"?a(p,g,l):(k(p,g,l),A(p,l)||s(l,p,g))),l.callbacks.afterNodeMorphed(p,g)),p)}function k(p,g,l){let h=g.nodeType;if(h===1){let v=p,_=g,w=v.attributes,$=_.attributes;for(let E of $)T(E.name,v,"update",l)||v.getAttribute(E.name)!==E.value&&v.setAttribute(E.name,E.value);for(let E=w.length-1;0<=E;E--){let R=w[E];if(R&&!_.hasAttribute(R.name)){if(T(R.name,v,"remove",l))continue;v.removeAttribute(R.name)}}A(v,l)||y(v,_,l)}(h===8||h===3)&&p.nodeValue!==g.nodeValue&&(p.nodeValue=g.nodeValue)}function y(p,g,l){if(p instanceof HTMLInputElement&&g instanceof HTMLInputElement&&g.type!=="file"){let h=g.value,v=p.value;P(p,g,"checked",l),P(p,g,"disabled",l),g.hasAttribute("value")?v!==h&&(T("value",p,"update",l)||(p.setAttribute("value",h),p.value=h)):T("value",p,"remove",l)||(p.value="",p.removeAttribute("value"))}else if(p instanceof HTMLOptionElement&&g instanceof HTMLOptionElement)P(p,g,"selected",l);else if(p instanceof HTMLTextAreaElement&&g instanceof HTMLTextAreaElement){let h=g.value,v=p.value;if(T("value",p,"update",l))return;h!==v&&(p.value=h),p.firstChild&&p.firstChild.nodeValue!==h&&(p.firstChild.nodeValue=h)}}function P(p,g,l,h){let v=g[l],_=p[l];if(v!==_){let w=T(l,p,"update",h);w||(p[l]=g[l]),v?w||p.setAttribute(l,""):T(l,p,"remove",h)||p.removeAttribute(l)}}function T(p,g,l,h){return p==="value"&&h.ignoreActiveValue&&g===document.activeElement?!0:h.callbacks.beforeAttributeUpdated(p,g,l)===!1}function A(p,g){return!!g.ignoreActiveValue&&p===document.activeElement&&p!==document.body}return c})();function u(c,k,y,P){if(c.head.block){let T=k.querySelector("head"),A=y.querySelector("head");if(T&&A){let p=a(T,A,c);return Promise.all(p).then(()=>{let g=Object.assign(c,{head:{block:!1,ignore:!0}});return P(g)})}}return P(c)}function a(c,k,y){let P=[],T=[],A=[],p=[],g=new Map;for(let h of k.children)g.set(h.outerHTML,h);for(let h of c.children){let v=g.has(h.outerHTML),_=y.head.shouldReAppend(h),w=y.head.shouldPreserve(h);v||w?_?T.push(h):(g.delete(h.outerHTML),A.push(h)):y.head.style==="append"?_&&(T.push(h),p.push(h)):y.head.shouldRemove(h)!==!1&&T.push(h)}p.push(...g.values());let l=[];for(let h of p){let v=document.createRange().createContextualFragment(h.outerHTML).firstChild;if(y.callbacks.beforeNodeAdded(v)!==!1){if("href"in v&&v.href||"src"in v&&v.src){let _,w=new Promise(function($){_=$});v.addEventListener("load",function(){_()}),l.push(w)}c.appendChild(v),y.callbacks.afterNodeAdded(v),P.push(v)}}for(let h of T)y.callbacks.beforeNodeRemoved(h)!==!1&&(c.removeChild(h),y.callbacks.afterNodeRemoved(h));return y.head.afterHeadMorphed(c,{added:P,kept:A,removed:T}),l}let m=(function(){function c(l,h,v){let{persistentIds:_,idMap:w}=p(l,h),$=k(v),E=$.morphStyle||"outerHTML";if(!["innerHTML","outerHTML"].includes(E))throw`Do not understand how to morph style ${E}`;return{target:l,newContent:h,config:$,morphStyle:E,ignoreActive:$.ignoreActive,ignoreActiveValue:$.ignoreActiveValue,restoreFocus:$.restoreFocus,idMap:w,persistentIds:_,pantry:y(),activeElementAndParents:P(l),callbacks:$.callbacks,head:$.head}}function k(l){let h=Object.assign({},e);return Object.assign(h,l),h.callbacks=Object.assign({},e.callbacks,l.callbacks),h.head=Object.assign({},e.head,l.head),h}function y(){let l=document.createElement("div");return l.hidden=!0,document.body.insertAdjacentElement("afterend",l),l}function P(l){let h=[],v=document.activeElement;if(v?.tagName!=="BODY"&&l.contains(v))for(;v&&(h.push(v),v!==l);)v=v.parentElement;return h}function T(l){let h=Array.from(l.querySelectorAll("[id]"));return l.getAttribute?.("id")&&h.push(l),h}function A(l,h,v,_){for(let w of _){let $=w.getAttribute("id");if(h.has($)){let E=w;for(;E;){let R=l.get(E);if(R==null&&(R=new Set,l.set(E,R)),R.add($),E===v)break;E=E.parentElement}}}}function p(l,h){let v=T(l),_=T(h),w=g(v,_),$=new Map;A($,w,l,v);let E=h.__idiomorphRoot||h;return A($,w,E,_),{persistentIds:w,idMap:$}}function g(l,h){let v=new Set,_=new Map;for(let{id:$,tagName:E}of l)_.has($)?v.add($):_.set($,E);let w=new Set;for(let{id:$,tagName:E}of h)w.has($)?v.add($):_.get($)===E&&w.add($);for(let $ of v)w.delete($);return w}return c})(),{normalizeElement:b,normalizeParent:f}=(function(){let c=new WeakSet;function k(A){return A instanceof Document?A.documentElement:A}function y(A){if(A==null)return document.createElement("div");if(typeof A=="string")return y(T(A));if(c.has(A))return A;if(A instanceof Node){if(A.parentNode)return new P(A);{let p=document.createElement("div");return p.append(A),p}}else{let p=document.createElement("div");for(let g of[...A])p.append(g);return p}}class P{constructor(p){this.originalNode=p,this.realParentNode=p.parentNode,this.previousSibling=p.previousSibling,this.nextSibling=p.nextSibling}get childNodes(){let p=[],g=this.previousSibling?this.previousSibling.nextSibling:this.realParentNode.firstChild;for(;g&&g!=this.nextSibling;)p.push(g),g=g.nextSibling;return p}querySelectorAll(p){return this.childNodes.reduce((g,l)=>{if(l instanceof Element){l.matches(p)&&g.push(l);let h=l.querySelectorAll(p);for(let v=0;v<h.length;v++)g.push(h[v])}return g},[])}insertBefore(p,g){return this.realParentNode.insertBefore(p,g)}moveBefore(p,g){return this.realParentNode.moveBefore(p,g)}get __idiomorphRoot(){return this.originalNode}}function T(A){let p=new DOMParser,g=A.replace(/<svg(\s[^>]*>|>)([\s\S]*?)<\/svg>/gim,"");if(g.match(/<\/html>/)||g.match(/<\/head>/)||g.match(/<\/body>/)){let l=p.parseFromString(A,"text/html");if(g.match(/<\/html>/))return c.add(l),l;{let h=l.firstChild;return h&&c.add(h),h}}else{let h=p.parseFromString("<body><template>"+A+"</template></body>","text/html").body.querySelector("template").content;return c.add(h),h}}return{normalizeElement:k,normalizeParent:y}})();return{morph:t,defaults:e}})();function Wt(n){if(!n)return"";try{return new TextDecoder("utf-8").decode(Uint8Array.from(atob(n),function(e){return e.charCodeAt(0)}))}catch(e){return console.error("bino: decode failed",e),""}}function jt(){return customElements.get("bn-context")?Promise.resolve():customElements.whenDefined("bn-context")}function oe(n,e){return new Promise(function(t){var i=Gt(n);function r(){var{quiet:s,time:o}=i(),u=n.querySelector("bn-layout-page");s>=60&&(!u||u.offsetWidth>0)||o>=2e3||e?.aborted?t():setTimeout(r,16)}r()})}function Kt(n,e,t){return new Promise(function(i){var r=Gt(n),s=0,o=0,u=0;function a(){var{quiet:m,time:b,loads:f,isNew:c,hasEmpty:k}=r();c&&ot(),(f||k&&b<1e4||Li(n,m))&&(s=b);var y=b-s;u=m&&y?u+Math.min(b-o,40):0,o=b;var P=u>=300;e.aborted||n.offsetWidth>0&&(P||y>=2e3)?i(P):setTimeout(function(){requestAnimationFrame(a)},b<2e3&&!t?0:250)}a()})}function ot(){window.componentRegisterIsRenderedResult=!1,window.componentRegisterFailures=[]}function Li(n,e){return!!(n.parentElement?.querySelector("bn-dataset[src], bn-datasource[src]")||e<5e3&&n.querySelector("bn-tree"))&&!window.componentRegisterIsRenderedResult&&!window.componentRegisterFailures?.length}function Gt(n){var e=performance.now(),t=e,i=[];return function(){var r=performance.now(),{geometry:s,loads:o,isNew:u,hasEmpty:a}=Ci(n);return(o||s.length!==i.length||s.some(function(m,b){return m!==i[b]}))&&(i=s,t=r),{quiet:r-t,time:r-e,loads:o,isNew:u,hasEmpty:a}}}function Ci(n){var e=n.getBoundingClientRect(),t=[],i=document.fonts.status==="loading",r=!1,s=!1;function o(u){u.querySelectorAll("*").forEach(function(a){var m=a.getBoundingClientRect();t.push(Math.round((m.x-e.x)*100),Math.round((m.y-e.y)*100),Math.round(m.width*100),Math.round(m.height*100)),a.componentOnReady&&!a.classList.contains("hydrated")&&(r=!0),a.complete===!1&&(i=!0),Yt(a)&&!Vt(a)&&!Vt(a.shadowRoot)&&(s=!0),a.shadowRoot&&o(a.shadowRoot)})}return o(n),n.shadowRoot&&o(n.shadowRoot),{geometry:t,loads:i||r,isNew:r,hasEmpty:s}}function De(n){return Array.from(n.querySelectorAll("*")).some(Yt)}function Yt(n){return n.localName.includes("-")&&!/^(bn|bino)-/.test(n.localName)}function Vt(n){return Array.from(n?.childNodes||[]).some(function(e){return e.localName?!/^(style|script|slot)$/.test(e.localName):e.nodeType===Node.TEXT_NODE&&!!e.data.trim()})}function Qt(n,e){var t=!1,i=0;function r(){t||(t=!0,setTimeout(function(){t=!1,s().length&&(clearTimeout(i),i=setTimeout(function(){document.querySelectorAll("bn-context").forEach(o)},150))},0))}function s(){return Array.from(document.querySelectorAll("bn-context")).filter(u)}function o(f){f.style.textRendering="geometricPrecision",f.offsetWidth,f.style.textRendering=""}function u(f){var c=getComputedStyle(f),k=f.clientWidth-parseFloat(c.paddingLeft)-parseFloat(c.paddingRight);if(k<=0)return!1;var y=f.classList.contains("bino-paged"),P=f.clientHeight-parseFloat(c.paddingTop)-parseFloat(c.paddingBottom),T=f.querySelectorAll(":scope > bn-layout-page"),A=!1,p=!1;return T.forEach(function(g){var l=g.offsetWidth,h=g.offsetHeight;if(!(l<=0)){var v=y&&e()>1,_=v&&!De(g)&&!g.classList.contains("bino-scaled")?e():1,w=Math.min(_,k/l,y?P/h:1),$=v&&!g.classList.contains("bino-drawn"),E=$&&w!==1;!E&&g.classList.contains("bino-draws")&&(A=!0,g.classList.contains("bino-current")&&delete f.dataset.turned),g.classList.toggle("bino-draws",E),!v&&w!==1&&!g.classList.contains("bino-drawn")&&g.classList.add("bino-scaled");var R=g.style.getPropertyValue("--bino-fit-scale");A||=R!==String(w),p||=!R,g.style.setProperty("--bino-fit-scale",String(w)),g.style.setProperty("--bino-fit-w",l+"px"),g.style.setProperty("--bino-fit-h",h+"px");var H=Math.min(T[0].offsetWidth/l,T[0].offsetHeight/h);g.style.setProperty("--bino-print-zoom",String(H<1?H*.99:1))}}),p&&o(f),A}var a=new ResizeObserver(r);a.observe(n);var m=new ResizeObserver(r);function b(){m.disconnect(),document.querySelectorAll("bn-context > bn-layout-page, bn-context.bino-paged").forEach(function(f){m.observe(f)}),s().forEach(o)}return{rebind:b,schedule:r}}function ze(){for(var n=document.activeElement;n?.shadowRoot?.activeElement;)n=n.shadowRoot.activeElement;return n}function ae(){return window.parent===window||document.hasFocus()}function at(n){for(var e of n.querySelectorAll("*")){if(e.matches("a[href], button, input")&&e.tabIndex>=0)return e;var t=e.shadowRoot&&at(e.shadowRoot);if(t)return t}return null}function xe(n){return n?"#page="+(n+1):""}var We=class{constructor(e,t){this.report=e,this.paged=!1,this.at=0,this._pages=Array.from(e.querySelectorAll(":scope > bn-layout-page")),this._contents=new Map,this._isMarked=!1,this._onDrawn=t,ot()}get count(){return this._pages.length}get waiting(){return this._pages.filter(Oi).length}pageOf(e){var t=/^#page=(\d+)$/.exec(e);if(t)return Math.max(0,Math.min(Number(t[1]),this.count)-1);var i=qi(e),r=i?this._pages.findIndex(s=>Xt(s,i)||Xt(this._contents.get(s),i)):0;return Math.max(0,r)}mostIn(e){var t=this._pages.map(function(i){var r=i.getBoundingClientRect();return Math.min(r.bottom,e.bottom)-Math.max(r.top,e.top)});return t.indexOf(Math.max(...t))}element(e){return this._pages[e]}setPaged(e){this.paged=e,this.paged&&!this._isMarked&&(this._isMarked=!0,this._pages.forEach(t=>{if(t.classList.add("bino-waits"),this.report.ownerDocument!==document){var i=document.createDocumentFragment();i.append(...t.childNodes),this._contents.set(t,i)}})),this.report.classList.toggle("bino-paged",this.paged),delete this.report.dataset.turned,this.paged?this.show(this.at):this._pages.forEach(this._fill,this)}show(e){e!==this.at&&(this.report.dataset.turned=e>this.at?"on":"back"),this.at=e,this._pages.forEach(function(t,i){t.classList.toggle("bino-current",i===e)}),this._fill(this._pages[e])}drawAgain(){this._pages.forEach(function(e){e.classList.remove("bino-drawn")})}drawCurrent(){return this.stop(),this._stop=new AbortController,this._waitFor(this._pages[this.at],this._stop.signal)}async drawRest(){this.stop();for(var e=this._stop=new AbortController,t=this._isMarked?this._pages.filter(function(o){return!o.classList.contains("bino-drawn")}):[];t.length&&!e.signal.aborted;){var i=t.reduce((o,u)=>this._distance(u)<this._distance(o)?u:o);t.splice(t.indexOf(i),1);var r=this._fill(i)||i===this._pages[this.at],s=this._waitFor(i,e.signal);r&&(i===this._pages[this.at]&&i.querySelector("bn-tree")?await Promise.race([s,new Promise(function(o){setTimeout(o,2e3)})]):await oe(i,e.signal))}}stop(){this._stop?.abort()}async _waitFor(e,t,i){var r=await Kt(e,t,i)||De(e);t.aborted||(e.classList.remove("bino-waits"),e.classList.toggle("bino-drawn",r),this._onDrawn(),r||this._waitFor(e,t,!0))}_distance(e){var t=this._pages.indexOf(e)-this.at;return t<0?-t+.5:t}_fill(e){var t=this._contents.get(e);return t?(this._contents.delete(e),e.append(t),!0):!1}};function Oi(n){return n.classList.contains("bino-waits")}function qi(n){try{return decodeURIComponent(n.slice(1))}catch{return""}}function Xt(n,e){if(!n)return!1;var t='[id="'+CSS.escape(e)+'"]';return!!n.querySelector(t)||Array.from(n.querySelectorAll("bn-text[value]")).some(function(i){var r=document.createElement("template");return r.innerHTML=i.getAttribute("value"),!!r.content.querySelector(t)})}function I(n){return n.type==="number_range"?[n.name,n.name+"_max"]:[n.name]}function j(n,e){var t=new URLSearchParams(n),i=new URLSearchParams;return e.forEach(function(r){t.getAll(r).forEach(function(s){i.append(r,s)})}),i.toString()}function we(n,e,t){var i=new URLSearchParams(e);return Object.entries(t).forEach(function([r,s]){i.delete(r),(s||[]).forEach(function(o){i.append(r,o)})}),j(i,n)}function Jt(n){return(n.multiple?n.defaults||[]:[n.default??""]).filter(Boolean)}function ie(n,e){var t=new URLSearchParams(e).getAll(n.name);n.multiple||(t=t.slice(0,1));var i=t.filter(Boolean);return!i.length&&!(t.length&&n.allowEmpty)&&(i=Jt(n)),[...new Set(i)]}function le(n,e){return new URLSearchParams(e).get(n.name+"_max")||""}function ye(n,e){return n.required&&!ie(n,e).length}function $e(n){return n.type==="number_range"&&n.options?.min!==void 0&&n.options?.max!==void 0}function je(n,e,t){var{min:i,max:r}=n.options,s=function(o,u){var a=parseFloat(o);return isNaN(a)?u:Math.min(Math.max(a,i),r)};return[s(e,i),s(t,r)]}function Ve(n,e,t){var i=(n.options?.items||[]).filter(function(s){return s.value||!n.multiple}),r=e.filter(function(s){return!i.some(function(o){return o.value===s})});return r.map(function(s){return{value:s,label:s+(n.optionsFailed?"":" ("+t.notListed+")")}}).concat(i.map(function(s){return{value:s.value,label:s.label||s.value}}))}function Ae(n){return n.label||n.name}function te(n,e,t,i){var r=[e[0]||"",t];if($e(n)&&(r=je(n,...r).map(String)),n.type==="number_range"){var[s,o]=r.map(i.number);return!s&&!o?i.empty:o?s?s+" "+i.to+" "+o:i.to+" "+o:i.from+" "+s}if(n.type==="select"){var u=Ve(n,e,i);return e.length?e.map(function(m){return u.find(function(b){return b.value===m}).label}).join(", "):u.find(function(m){return!m.value})?.label||i.none}if(!e.length)return i.empty;if(n.type==="number")return i.number(e[0]);var a=n.type==="date"?new Date(e[0]+"T00:00"):n.type==="date_time"?new Date(e[0]):NaN;return isNaN(a)||new Date(e[0].slice(0,10)).getUTCDate()!==Number(e[0].slice(8,10))?e[0]:a.toLocaleString(i.locale,n.type==="date"?{dateStyle:"medium"}:{dateStyle:"medium",timeStyle:"short"})}function Bi(n,e){var[t,i]=[e,""].map(function(r){var s=ie(n,r);if(n.type!=="number_range")return s.sort();var o=[s[0]||"",le(n,r)];return $e(n)?je(n,...o):o});return t.join(`
`)===i.join(`
`)}var Zt=3;function ei(n,e,t,i){return n.filter(function(r){return!t[r.name]&&!Bi(r,e)}).flatMap(function(r){var s=ie(r,e),o=Ae(r)+": ",u=Object.fromEntries(I(r).map(function(b){return[b,null]})),a=!r.required;if(r.type!=="select"||!s.length||s.length>Zt){var m=o+(s.length>Zt?i.chosen(s.length):te(r,s,le(r,e),i));return[{param:r.name,text:m,name:m,changes:a?u:null}]}return r.multiple&&r.allowEmpty&&Jt(r).length&&(u={[r.name]:[""]}),s.map(function(b){var f=te(r,[b],"",i),c=s.filter(function(k){return k!==b});return{param:r.name,text:f,name:o+f,changes:c.length?{[r.name]:c}:a?u:null}})})}function ti(n,e){var t=n.filter(function(i){return!i.required&&!e[i.name]}).flatMap(I);return Object.fromEntries(t.map(function(i){return[i,null]}))}function U(n){return F`<svg class="icon" viewBox="0 0 24 24" aria-hidden="true">${n}</svg>`}var C={sidebar:U(F`<rect x="3.5" y="4.5" width="17" height="15" rx="1.5"/><path d="M9 4.5v15"/>`),menu:U(F`<path d="M4 6.5h16M4 12h16M4 17.5h16"/>`),close:U(F`<path d="M6 6l12 12M18 6L6 18"/>`),filter:U(F`<path d="M4 5h16l-6.2 7.4V19l-3.6-2v-4.6z"/>`),lock:U(F`<rect x="5.5" y="10.5" width="13" height="9" rx="1.5"/><path d="M8.5 10.5V8a3.5 3.5 0 0 1 7 0v2.5"/>`),down:U(F`<path d="M6 9.5l6 6 6-6"/>`),check:U(F`<path d="M5 12.5l4.5 4.5L19 7.5"/>`),less:U(F`<path d="M5.5 12h13"/>`),previous:U(F`<path d="M14.5 5l-7 7 7 7"/>`),next:U(F`<path d="M9.5 5l7 7-7 7"/>`),fluent:U(F`<path d="M5 4h14v6H5zM5 14h14v6H5z"/>`),paged:U(F`<path d="M5 4h14v16H5z"/>`),more:U(F`<path d="M5.5 12h13M12 5.5v13"/>`)};var Fi={locale:"en-GB",number:function(n){return n},sidebar:"Menu and filters",fold:"Fold the sidebar",unfold:"Open the sidebar",openSheet:"Open menu and filters",close:"Close",menu:"Pages",morePages:"More",filters:"Filters",openFilters:function(n){return"Open the filters"+(n?", "+n+" active":"")},readAt:"Data read on",chosen:function(n){return n+" chosen"},none:"No selection",empty:"empty",choose:"Please choose",notListed:"not in the list",optionsFailed:"Options could not be loaded.",badValue:"Enter a valid value.",badFilter:"A filter has no valid value.",chooseValue:"Choose a value.",chooseRange:"Choose a range.",fullRange:"Use the full range",required:"required",locked:"cannot be changed here",search:"Search",nothingFound:"Nothing found",from:"from",to:"to",minimum:"minimum",maximum:"maximum",less:"less",more:"more",activeFilters:"Active filters",remove:function(n){return"Remove "+n},reset:"Reset",resetAll:"Reset all filters",view:"View",views:{fluent:{name:"Fluent",label:"Fluent, all pages below each other"},paged:{name:"Pages",label:"Pages, one at a time"}},previousPage:"Previous page",nextPage:"Next page",pageOf:function(n,e){return"Page "+n+" of "+e},notPrinted:function(n,e){return n+" of "+e+(n===1?" pages is missing here. It was":" pages are missing here. They were")+" not drawn yet. Print again in a moment."},loading:function(n){return"Loading "+(n||"the page")+"."},late:"This takes longer than usual.",cancel:"Cancel",missingTitle:"Required parameters missing",refusedTitle:function(n){return n===1?"This value cannot be used":"These values cannot be used"},refused:function(n,e){return n+': "'+e+'" is not allowed.'},fillIn:["Please fill in the required fields marked with","to view the report."],notFoundTitle:"Page not found",notFound:"There is no page at this address.",chooseInMenu:"Choose a page in the menu.",failedTitle:"This page could not be loaded",failed:"Something went wrong on the server.",tryLater:"Try again later.",errorID:function(n){return"Error ID: "+n+". Please add it when you report this problem."},loadFailedTitle:"The page could not be loaded",notChanged:"The page below has not changed.",tryAgain:"Try again, or reload this page.",noAnswer:"The server did not answer.",tooMany:"Too many requests.",tryIn:function(n){return"Try again in "+n+(n==="1"?" second.":" seconds.")},noReportPage:"The answer is no page of this report.",status:function(n){return"The server answered with HTTP "+n+"."}},Ni={locale:"de-DE",number:function(n){return n.replace(".",",")},sidebar:"Men\xFC und Filter",fold:"Seitenleiste einklappen",unfold:"Seitenleiste \xF6ffnen",openSheet:"Men\xFC und Filter \xF6ffnen",close:"Schlie\xDFen",menu:"Seiten",morePages:"Mehr",filters:"Filter",openFilters:function(n){return"Filter \xF6ffnen"+(n?", "+n+" aktiv":"")},readAt:"Daten gelesen am",chosen:function(n){return n+" gew\xE4hlt"},none:"Keine Auswahl",empty:"leer",choose:"Bitte w\xE4hlen",notListed:"nicht in der Liste",optionsFailed:"Die Optionen konnten nicht geladen werden.",badValue:"Bitte einen g\xFCltigen Wert eingeben.",badFilter:"Ein Filter hat keinen g\xFCltigen Wert.",chooseValue:"Bitte einen Wert w\xE4hlen.",chooseRange:"Bitte einen Bereich w\xE4hlen.",fullRange:"Ganzen Bereich \xFCbernehmen",required:"Pflichtfeld",locked:"hier nicht \xE4nderbar",search:"Suchen",nothingFound:"Nichts gefunden",from:"ab",to:"bis",minimum:"Minimum",maximum:"Maximum",less:"weniger",more:"mehr",activeFilters:"Aktive Filter",remove:function(n){return n+" entfernen"},reset:"Zur\xFCcksetzen",resetAll:"Alle Filter zur\xFCcksetzen",view:"Ansicht",views:{fluent:{name:"Flie\xDFend",label:"Flie\xDFend, alle Seiten untereinander"},paged:{name:"Seiten",label:"Seiten, eine nach der anderen"}},previousPage:"Vorige Seite",nextPage:"N\xE4chste Seite",pageOf:function(n,e){return"Seite "+n+" von "+e},notPrinted:function(n,e){return n+" von "+e+(n===1?" Seiten fehlt hier. Sie war":" Seiten fehlen hier. Sie waren")+" noch nicht gezeichnet. Bitte gleich noch einmal drucken."},loading:function(n){return"L\xE4dt "+(n||"die Seite")+"."},late:"Das dauert l\xE4nger als sonst.",cancel:"Abbrechen",missingTitle:"Es fehlen Angaben",refusedTitle:function(n){return n===1?"Dieser Wert ist nicht m\xF6glich":"Diese Werte sind nicht m\xF6glich"},refused:function(n,e){return n+": \u201E"+e+"\u201C ist nicht erlaubt."},fillIn:["Bitte die Felder mit","ausf\xFCllen, um den Bericht zu sehen."],notFoundTitle:"Seite nicht gefunden",notFound:"Unter dieser Adresse gibt es keine Seite.",chooseInMenu:"Bitte eine Seite im Men\xFC w\xE4hlen.",failedTitle:"Diese Seite konnte nicht geladen werden",failed:"Auf dem Server ist ein Fehler aufgetreten.",tryLater:"Bitte sp\xE4ter noch einmal versuchen.",errorID:function(n){return"Fehler-ID: "+n+". Bitte bei einer Meldung mit angeben."},loadFailedTitle:"Die Seite konnte nicht geladen werden",notChanged:"Die Seite darunter ist unver\xE4ndert.",tryAgain:"Bitte noch einmal versuchen oder diese Seite neu laden.",noAnswer:"Der Server hat nicht geantwortet.",tooMany:"Zu viele Anfragen.",tryIn:function(n){return"Bitte in "+n+(n==="1"?" Sekunde":" Sekunden")+" noch einmal versuchen."},noReportPage:"Die Antwort ist keine Seite dieses Berichts.",status:function(n){return"Der Server hat mit HTTP "+n+" geantwortet."}};function lt(n){return n==="de"?Ni:Fi}var q=L`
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
`;var ht=class extends M{static properties={chips:{type:Array},texts:{type:Object}};static styles=[q,L`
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
  `];render(){return this.chips.length?d`
      <ul aria-label=${this.texts.activeFilters} @wheel=${this._onWheel}>
        ${this.chips.map(e=>d`
          <li><span title=${e.text}>${e.text}</span>${e.changes?d`
            <button type="button" aria-label=${this.texts.remove(e.name)} @click=${()=>this._onRemove(e)}>${C.close}</button>`:""}
          </li>`)}
      </ul>
      ${this.chips.some(e=>e.changes)?d`
        <button type="button" class="link" @click=${this._onReset}>${this.texts.reset}</button>`:""}
    `:""}willUpdate(){this._hadFocus=!!this.renderRoot.activeElement}updated(){this._hadFocus&&!this.renderRoot.activeElement&&[...this.renderRoot.querySelectorAll("li button")].at(-1)?.focus()}_onWheel(e){var t=e.currentTarget,i=t.scrollLeft;t.scrollLeft+=e.deltaY,t.scrollLeft!==i&&e.preventDefault()}_onRemove(e){this.dispatchEvent(new CustomEvent("bino-change",{detail:{changes:e.changes,wait:0},bubbles:!0,composed:!0}))}_onReset(){this.dispatchEvent(new CustomEvent("bino-reset",{bubbles:!0,composed:!0}))}};customElements.define("bino-chips",ht);var{I:Un}=Dt;var ii=n=>n.strings===void 0;var Ui={},ni=(n,e=Ui)=>n._$AH=e;var he=se(class extends G{constructor(n){if(super(n),n.type!==W.PROPERTY&&n.type!==W.ATTRIBUTE&&n.type!==W.BOOLEAN_ATTRIBUTE)throw Error("The `live` directive is not allowed on child or event bindings");if(!ii(n))throw Error("`live` bindings can only contain a single expression")}render(n){return n}update(n,[e]){if(e===B||e===S)return e;let t=n.element,i=n.name;if(n.type===W.PROPERTY){if(e===t[i])return B}else if(n.type===W.BOOLEAN_ATTRIBUTE){if(!!e===t.hasAttribute(i))return B}else if(n.type===W.ATTRIBUTE&&t.getAttribute(i)===e+"")return B;return ni(n),e}});var dt=!1,ri=[],ut;function Se(){clearTimeout(ut),dt=!1,ri.splice(0).forEach(function(n){n()})}window.addEventListener("pointerdown",function(n){clearTimeout(ut),dt=n.button===0},!0);window.addEventListener("click",Se,!0);window.addEventListener("pointerup",function(){ut=setTimeout(Se,100)},!0);window.addEventListener("pointercancel",Se,!0);window.addEventListener("contextmenu",Se,!0);window.addEventListener("blur",Se);function pt(n){dt?ri.push(n):n()}var si=L`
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
`,ct=class extends M{static properties={items:{type:Array},values:{type:Array},multiple:{type:Boolean},texts:{type:Object},_search:{state:!0}};constructor(){super(),this._search="",this.addEventListener("keydown",this._onKeydown)}createRenderRoot(){return this}render(){var e=this._found();return d`
      <input type="search" class="field" aria-label=${this.texts.search} placeholder=${this.texts.search} autocomplete="off"
        .value=${he(this._search)} @input=${t=>{this._search=t.target.value}}>
      <ul>${e.map(t=>d`<li>${this._renderItem(t,this.values.includes(t.value))}</li>`)}</ul>
      ${e.length?"":d`<p role="status">${this.texts.nothingFound}</p>`}
    `}_found(){var e=this._search.trim().toLocaleLowerCase();return this.items.filter(function(t){return t.label.toLocaleLowerCase().includes(e)})}_renderItem(e,t){return this.multiple?d`<label><input type="checkbox" value=${e.value} .checked=${he(t)} @change=${()=>this._pick(e)}><span>${e.label}</span></label>`:d`<button type="button" value=${e.value} aria-pressed=${t?"true":"false"} @click=${()=>this._pick(e)}>
      <span>${e.label}</span>${t?C.check:""}</button>`}_pick(e){this.dispatchEvent(new CustomEvent("pick",{detail:e.value}))}_onKeydown(e){if(e.key==="ArrowDown"||e.key==="ArrowUp"){e.preventDefault();var t=Array.from(this.querySelectorAll("input, li button")),i=t.indexOf(e.target);t[Math.max(0,Math.min(i+(e.key==="ArrowDown"?1:-1),t.length-1))].focus()}else e.key==="Enter"&&e.target.type==="search"&&this._search.trim()&&this._found().length&&(e.preventDefault(),this._pick(this._found()[0]))}};customElements.define("bino-picker",ct);var de=8,ft=class extends M{static properties={open:{type:Boolean,reflect:!0},label:{type:String},dock:{type:Boolean,reflect:!0},messageEnd:{type:Function}};static styles=[q,L`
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
    :host([dock]) #box {
      width: 330px;
      border-radius: 16px;
      box-shadow: 0 14px 40px rgb(0 0 0 / 0.4);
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
  `];constructor(){super(),this.open=!1,this._follow=this._follow.bind(this),this._onPointerdown=this._onPointerdown.bind(this),this.addEventListener("keydown",this._onKeydown),this.addEventListener("focusout",this._onFocusout)}disconnectedCallback(){super.disconnectedCallback(),this._setOpen(!1)}render(){return d`
      <slot name="button" @click=${this._onClick}></slot>
      <div id="box" role="dialog" aria-label=${this.label} tabindex="-1" ?hidden=${!this.open}><slot></slot></div>`}get _button(){return this.querySelector(':scope > [slot="button"]')}updated(){this._button.setAttribute("aria-haspopup","dialog"),this._button.setAttribute("aria-expanded",this.open?"true":"false"),this.open&&this._place()}_setOpen(e){this.open!==e&&(this.open=e,document[e?"addEventListener":"removeEventListener"]("pointerdown",this._onPointerdown,!0),e?this._frame=requestAnimationFrame(this._follow):cancelAnimationFrame(this._frame),this.dispatchEvent(new CustomEvent("toggle")))}close(){this.open&&this._hasFocus()&&ae()&&this._button.focus(),this._setOpen(!1)}_hasFocus(){for(var e=ze();e;e=e.parentNode||e.host)if(e===this)return!0;return!1}async _onClick(){if(this.open){this.close();return}if(this._setOpen(!0),await new Promise(function(i){setTimeout(i,0)}),!!this.open){var e=window.matchMedia("(pointer: coarse)").matches,t=this.querySelector(":scope > :not([slot])");(!e&&at(t.shadowRoot||t)||this.renderRoot.getElementById("box")).focus()}}_follow(){this._frame=requestAnimationFrame(this._follow),this._place()}_place(){var e=this._button.getBoundingClientRect();if(!e.width){this._setOpen(!1);return}var t=this.renderRoot.getElementById("box"),i=this.dock?17:de,r=window.innerHeight-e.bottom-i-de,s=e.top-i-de;this.messageEnd&&(s=Math.max(s-this.messageEnd(),Math.min(s,130)));var o=r>=Math.min(300,s);t.style.minWidth=e.width+"px",t.style.maxWidth=window.innerWidth-2*de+"px";var u=Math.max(de,Math.min(e.left,window.innerWidth-t.offsetWidth-de));Object.assign(t.style,{left:u+"px",maxHeight:Math.min(o?r:s,this.dock?1/0:480)+"px",top:o?e.bottom+i+"px":"auto",bottom:o?"auto":window.innerHeight-e.top+i+"px",transformOrigin:e.left+e.width/2-u+"px "+(o?"0":"100%")})}_onPointerdown(e){e.composedPath().includes(this)||this.close()}_onFocusout(e){e.relatedTarget&&!this.contains(e.relatedTarget)&&this._setOpen(!1)}_onKeydown(e){!this.open||e.key!=="Escape"||(e.stopPropagation(),this.close())}};customElements.define("bino-popup",ft);var Hi=6,Ii=20,Di=2,oi=document.createElement("canvas").getContext("2d"),mt=class extends M{static properties={param:{type:Object},state:{type:Object},epoch:{type:Number},inRow:{type:Boolean,reflect:!0,attribute:"in-row"},inMenu:{type:Boolean},messageEnd:{type:Function},texts:{type:Object},_halfTyped:{state:!0},_isOpen:{state:!0}};static styles=[q,si,L`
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
    :host([in-row]) .popup > .link {
      align-self: start;
    }
    :host([in-row]) .picker {
      width: auto;
      white-space: nowrap;
    }
    /* The label is cut before the value is. */
    :host([in-row]) .picker > span {
      display: flex;
      max-width: 270px;
    }
    :host([in-row]) .picker span span, :host([in-row]) .picker b {
      overflow: hidden;
      text-overflow: ellipsis;
    }
    :host([in-row]) .picker b {
      flex: none;
      max-width: 170px;
      margin-left: 0.3em;
    }
    :host([in-row]) .picker.fixed {
      padding: 5px 2px;
      border-color: transparent;
    }
    :host([in-row]) .picker.fixed b {
      font-weight: 400;
      color: inherit;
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
  `];constructor(){super(),this._typed=new Map,this._halfTyped=!1,this._isOpen=!1}willUpdate(e){e.has("epoch")&&(this._forgetTyped(),this._close())}updated(e){!e.has("_halfTyped")&&!e.has("param")||this.dispatchEvent(new CustomEvent("bino-bad",{detail:{name:this.param.name,isBad:this._halfTyped},bubbles:!0,composed:!0}))}_forgetTyped(){this._typed.clear(),this._halfTyped=!1,this.renderRoot.querySelectorAll("input").forEach(function(e){e.validity.badInput&&(e.value="")})}_close(){this.renderRoot.querySelector("bino-popup")?.close()}render(){var{param:e,state:t,texts:i}=this,r="param-"+e.name,s=this._typed.size>0,o=this._halfTyped?i.badValue:s?"":t.refused?t.refused.reason:t.missing?e.type==="select"?i.chooseValue:$e(e)?i.chooseRange:i.badValue:"",u=[e.description?r+"-desc":"",e.optionsFailed?r+"-options":"",o?r+"-error":""].filter(Boolean).join(" ")||S,a={id:r,label:Ae(e),describedBy:u,invalid:!!o},m=d`
      ${t.fixed?this._renderLocked(a):this._renderControl(a)}
      ${e.optionsFailed?d`<p class="note error" id="${r}-options">${i.optionsFailed}</p>`:""}
      ${o?d`<p class="note error" id="${r}-error">${o}</p>`:""}
    `;return this.inRow?this._renderPopup({...a,id:r+"-button"},t.missing?i.choose:t.values.length>Di?String(t.values.length):te(e,t.values,t.max,i),m):m}_renderPopup({id:e,label:t,describedBy:i,invalid:r},s,o){var{param:u,state:a,texts:m}=this,b=u.required&&!a.fixed;return d`
      <bino-popup .label=${t} .messageEnd=${this.messageEnd} @toggle=${f=>{this._isOpen=f.target.open}}>
        <button slot="button" type="button" class="picker ${a.fixed?"fixed":""} ${r||u.optionsFailed?"error":""}" id=${e} aria-describedby=${i}
          title=${this.inRow?t+": "+s:S}>
          ${a.fixed?C.lock:""}<span><span>${t}</span>${b?d`<i class="required" aria-hidden="true">*</i><i class="hidden-text"> (${m.required})</i>`:""}: <b>${s}</b>${a.fixed?d`<i class="hidden-text"> (${m.locked})</i>`:""}</span>${C.down}
        </button>
        <div class="popup">${o}</div>
      </bino-popup>`}_renderLabel({id:e,label:t},i,r){var s=d`${t}${this.param.required&&!this.state.fixed?d`<span class="required" aria-hidden="true">*</span>`:""}${this.param.required&&!this.state.fixed&&this.param.type==="select"?d`<span class="hidden-text"> (${this.texts.required})</span>`:""}`;return d`
      <div class="label">
        ${r?d`<label for=${r}>${s}</label>`:d`<span id="${e}-label">${s}</span>`}
        ${i?d`<span class="side">${i}</span>`:""}
      </div>
      ${this._renderDescription(e)}`}_renderDescription(e){return this.param.description?d`<p class="note" id="${e}-desc">${this.param.description}</p>`:""}_renderLocked(e){var{param:t,state:i,texts:r}=this;return d`
      ${this._renderLabel(e)}
      <p class="locked" id=${e.id}>${C.lock}<span>${te(t,i.values,i.max,r)} (${r.locked})</span></p>`}_renderControl(e){var{param:t,state:i}=this,r=t.options||{};switch(t.type){case"select":return this._renderSelect(e);case"number_range":return $e(t)?this._renderSliders(e):this._renderRange(e,r);case"number":return d`
          ${this._renderLabel(e,"",e.id)}
          <div class="fields">
            ${this._renderStep(e,-1,r.min)}
            ${this._renderField(e,"number",t.name,i.values[0],r)}
            ${this._renderStep(e,1,r.max)}
          </div>`;default:{var s=t.type==="date"?"date":t.type==="date_time"?"datetime-local":"text";return d`
          ${this._renderLabel(e,"",e.id)}
          ${this._renderField(e,s,t.name,i.values[0],r)}`}}}_renderField(e,t,i,r,s){return d`<input type=${t} class="field" id=${e.id} name=${i} aria-label=${e.name||S}
      .value=${he(this._typed.get(i)??(r||""))}
      placeholder=${this.param.default??""} min=${s.min??S} max=${s.max??S} step=${s.step??S}
      aria-required=${this.param.required&&i===this.param.name?"true":S} aria-invalid=${e.invalid?"true":"false"}
      aria-describedby=${e.describedBy} autocomplete="off"
      @input=${this._onType} @change=${({target:o})=>pt(()=>this._send(o,!1))} @blur=${({target:o})=>pt(()=>this._send(o,!0))} @keydown=${this._onKeydown}>`}_renderStep({label:e},t,i){var{param:r,state:s,texts:o}=this,u=parseFloat(this._typed.get(r.name)??s.values[0]);return d`<button type="button" class="icon-button" tabindex="-1" aria-label="${e}: ${t<0?o.less:o.more}"
      aria-disabled=${i!==void 0&&u*t>=i*t?"true":"false"} @click=${()=>this._onStep(t)}>
      ${t<0?C.less:C.more}</button>`}_renderRange(e,t){var{param:i,state:r,texts:s}=this,o=e.invalid&&!!r.refused&&r.refused.value!==r.values[0],u=e.invalid&&!(o&&r.refused.value===r.max),a=(m,b,f)=>({...e,id:m,name:e.label+" "+b,invalid:f});return d`
      ${this._renderLabel(e,"",e.id)}
      <div class="fields">
        ${this._renderField(a(e.id,s.minimum,u),"number",i.name,r.values[0],t)}
        <span>${s.to}</span>
        ${this._renderField(a(e.id+"-max",s.maximum,o),"number",i.name+"_max",r.max,t)}
      </div>`}_renderSliders(e){var{param:t,state:i,texts:r}=this,{min:s,max:o,step:u}=t.options,[a,m]=je(t,this._typed.get(t.name)??i.values[0],this._typed.get(t.name+"_max")??i.max),b=c=>o>s?(c-s)/(o-s)*100:0,f=(c,k,y,P,T)=>d`
      <input type="range" id=${c} name=${k} class=${T?"above":""} aria-label="${e.label} ${P}"
        min=${s} max=${o} step=${u??1} .value=${he(String(y))}
        aria-describedby=${e.describedBy} @input=${this._onSlide} @change=${this._onSlid}>`;return d`
      ${this._renderLabel(e,r.number(String(a))+" "+r.to+" "+r.number(String(m)),e.id)}
      <div class="sliders" style="--from: ${b(a)}%; --rest: ${100-b(m)}%">
        ${f(e.id,t.name,a,r.minimum,b(a)>50)}
        ${f(e.id+"-max",t.name+"_max",m,r.maximum,!1)}
      </div>
      ${i.missing&&!this._typed.size?d`
        <button type="button" class="link" @click=${this._onFullRange}>${r.fullRange}</button>`:""}
      ${(this.inRow||this.inMenu)&&i.isSent&&!t.required?d`
        <button type="button" class="link" @click=${this._onNoRange}>${r.reset}</button>`:""}`}_renderSelect(e){var{param:t,state:i,texts:r}=this,s=Ve(t,i.values,r),o=!i.values.length,u=t.required&&!t.multiple?r.choose:te(t,[],"",r),a=c=>o?c.value==="":i.values.includes(c.value);if(s.length<=Hi&&s.every(c=>c.label.length<=Ii)){var m=!t.multiple&&s.length>1&&s.length*(this._widthOf(s)+16)<=232,b=s.findIndex(a);return d`
        ${this._renderLabel(e,o&&b<0?u:t.multiple?r.chosen(i.values.length):"")}
        <div id=${e.id} class=${m?"segments":"pills"} role="group" aria-labelledby="${e.id}-label" aria-describedby=${e.describedBy}
          style="--count: ${s.length}; --at: ${b}">
          ${m&&b>=0?d`<span class="marker"></span>`:""}
          ${s.map(c=>d`<button type="button" value=${c.value} aria-pressed=${a(c)?"true":"false"}
            @click=${()=>this._onPick(c.value,!0)}>${c.label}</button>`)}
        </div>`}this._canBeNone()&&!t.multiple&&!s.some(c=>c.value==="")&&s.unshift({value:"",label:r.none});var f=this._isOpen?d`
      <bino-picker .items=${s} .values=${o?[""]:i.values} .multiple=${!!t.multiple} .texts=${r}
        @pick=${c=>this._onPick(c.detail)}></bino-picker>`:"";return this.inRow?d`${this._renderLabel(e,t.multiple?o?u:r.chosen(i.values.length):"")}${f}`:d`
      ${this._renderDescription(e.id)}
      ${this._renderPopup(e,o?u:t.multiple?String(i.values.length):te(t,i.values,"",r),f)}`}_widthOf(e){var{fontSize:t,fontFamily:i}=getComputedStyle(this);return oi.font="600 "+t+" "+i,Math.max(...e.map(r=>oi.measureText(r.label).width))}_canBeNone(){return!this.param.required&&!this.param.default}_onPick(e,t){var{param:i,state:r,texts:s}=this,o=r.values.filter(m=>m!==e),u=o.length<r.values.length,a;if(i.multiple)a=Ve(i,u?o:o.concat(e),s).map(m=>m.value).filter(m=>m===e?!u:o.includes(m));else{if(this._close(),u&&!(t&&this._canBeNone()))return;a=u||!e?[]:[e]}!a.length&&i.allowEmpty&&(i.multiple||i.default)&&(a=[""]),this._change({[i.name]:a},i.multiple?400:0)}_onType(e){this._typed.set(e.target.name,e.target.value),this._halfTyped=!1,this.requestUpdate()}_onKeydown(e){if(e.key==="Enter"&&!e.isComposing){if(this._send(e.target,!0),!this._isOpen||e.target.validity.badInput)return;e.preventDefault(),this._close()}else e.key==="Escape"&&(this._isOpen||this.inMenu)&&(this._forgetTyped(),this.requestUpdate())}_send(e,t){var{name:i,value:r,type:s,validity:o}=e;if(!(!this._typed.has(i)&&!o.badInput)){if(o.badInput){this._halfTyped=t;return}if(!(!t&&s.startsWith("date")&&r&&r<"1000")){this._typed.delete(i),this.requestUpdate(),r=r.trim();var u=(i===this.param.name?this.state.values[0]:this.state.max)||"";r!==u&&this._change({[i]:r?[r]:null},0)}}}_onStep(e){var t=this.renderRoot.getElementById("param-"+this.param.name);e<0?t.stepDown():t.stepUp(),this._typed.set(t.name,t.value),this._send(t,!0)}_onSlide(e){var[t,i]=this.renderRoot.querySelectorAll(".sliders input");parseFloat(t.value)>parseFloat(i.value)&&(e.target===t?t.value=i.value:i.value=t.value),this._typed.set(t.name,t.value),this._typed.set(i.name,i.value),this.requestUpdate()}_onFullRange(){this._onSlide({}),this.renderRoot.querySelector(".sliders input").focus(),this._onSlid()}_onNoRange(){this.renderRoot.querySelector(".sliders input").focus(),this._change(Object.fromEntries(I(this.param).map(e=>[e,null])),0)}_onSlid(){var e=Object.fromEntries(Array.from(this._typed,([t,i])=>[t,[i]]));this._typed.clear(),this._change(e,0)}_change(e,t){var{param:i,state:r}=this,s=we(I(i),"",e);this.state={...r,values:i.name in e?ie(i,s):r.values,max:i.name+"_max"in e?le(i,s):r.max,isSent:!!s,refused:null},this.dispatchEvent(new CustomEvent("bino-change",{detail:{changes:e,wait:t},bubbles:!0,composed:!0}))}};customElements.define("bino-filter",mt);var gt=class extends M{static properties={params:{type:Array},query:{type:String},pageQuery:{type:String},invalid:{type:Array},fixed:{type:Object},canReset:{type:Boolean},inMenu:{type:Boolean},messageEnd:{type:Function},epoch:{type:Number},row:{type:Boolean,reflect:!0},texts:{type:Object}};static styles=[q,L`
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
  `];render(){return d`
      <div role="group" aria-label=${this.texts.filters}>
        ${this.params.map(e=>d`
          <bino-filter .param=${e} .state=${this._stateOf(e)} .epoch=${this.epoch} .inRow=${this.row} .inMenu=${this.inMenu} .messageEnd=${this.messageEnd} .texts=${this.texts}></bino-filter>`)}
      </div>
      ${this.canReset?d`<button type="button" class="link" @click=${this._onReset}>${this.texts.resetAll}</button>`:""}
    `}_stateOf(e){var t=this.fixed[e.name];if(t)return{fixed:!0,values:t.filter(Boolean),max:this.fixed[e.name+"_max"]?.[0]||""};var i=j(this.query,I(e))===j(this.pageQuery,I(e));return{values:ie(e,this.query),max:le(e,this.query),isSent:!!j(this.query,I(e)),missing:ye(e,this.query),refused:i&&this.invalid.find(r=>r.name===e.name)}}_onReset(){this.dispatchEvent(new CustomEvent("bino-reset",{bubbles:!0,composed:!0}))}};customElements.define("bino-filters",gt);var ke=class extends G{constructor(e){if(super(e),this.it=S,e.type!==W.CHILD)throw Error(this.constructor.directiveName+"() can only be used in child bindings")}render(e){if(e===S||e==null)return this._t=void 0,this.it=e;if(e===B)return e;if(typeof e!="string")throw Error(this.constructor.directiveName+"() called with a non-string value");if(e===this.it)return this._t;this.it=e;let t=[e];return t.raw=t,this._t={_$litType$:this.constructor.resultType,strings:t,values:[]}}};ke.directiveName="unsafeHTML",ke.resultType=1;var ai=se(ke);var bt=class extends M{static properties={markup:{type:String},line:{type:Boolean,reflect:!0}};static styles=[q,L`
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
    :host([line]) :is(ul, ol) {
      display: flex;
      flex-wrap: inherit;
      gap: 4px 16px;
      padding: 0;
      list-style: none;
    }
    :host([line]) :is(ul, ol, blockquote) {
      margin: 0;
    }
    :host([line]) img {
      width: auto;
      max-height: 24px;
    }
    :host([line][place="header"]) {
      flex-wrap: nowrap;
      max-height: 40px;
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
    :host([line][place="header"]) img {
      max-height: none;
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
  `];render(){return ai(this.markup||"")}updated(){this.line&&this.renderRoot.querySelectorAll("br").forEach(function(e){e.replaceWith("\u2002")}),this.getAttribute("place")==="header"&&this.renderRoot.querySelectorAll("p").forEach(function(e){if(!(e.childNodes.length<2||!e.firstChild.matches?.("img, a:has(> img)"))){var t=document.createElement("span");t.append(...[...e.childNodes].slice(1)),e.append(t),e.classList.add("logo")}}),this.renderRoot.querySelectorAll("a[href]").forEach(function(e){var t=document.createElement("a");t.href=e.getAttribute("href"),!(!t.protocol.startsWith("http")||t.origin===window.location.origin)&&(e.setAttribute("target","_blank"),e.setAttribute("rel",((e.getAttribute("rel")||"")+" noopener").trim()))})}};customElements.define("bino-markup",bt);var Ee=4;function zi(n){var e=n.split(/[^\p{L}\p{N}]+/u).filter(Boolean);return e.length>1?e[0][0]+e[1][0]:(e[0]||n).slice(0,2)}function li(n){var e=[];return n.forEach(function(t){var i=e.at(-1);i&&i.title===t.group?i.entries.push(t):e.push({title:t.group,entries:[t]})}),e}var vt=class extends M{static properties={entries:{type:Array},current:{type:Object},loading:{type:Boolean},query:{type:String},folded:{type:Boolean,reflect:!0},tabs:{type:Boolean,reflect:!0},texts:{type:Object},_tip:{state:!0},_rest:{state:!0}};static styles=[q,L`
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
      gap: ${Ee}px;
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
      max-width: min(320px, var(--room)); /* nothing else says which page is open */
      font-weight: 550; /* a bold one would move the others */
    }
    .tab span {
      overflow: hidden;
      text-overflow: ellipsis;
    }
    .tab .title {
      flex: 0 1 auto;
    }
    .tab .group-name {
      flex: 0 100000 auto; /* it goes before the title does. With less the title loses a letter */
      min-width: 2em;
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
  `];constructor(){super(),this.entries=[],this._tip=null,this._rest=[],this._resize=new ResizeObserver(this._layout.bind(this))}render(){return d`
      <nav aria-label=${this.texts.menu} @keydown=${this._onKeydown}>
        <span id="marker"></span>
        ${this.tabs?this._renderTabs():this._renderGroups(this.entries)}
      </nav>
      ${this.folded&&this._tip?d`<span id="tip" aria-hidden="true" style=${Ie(this._tip.place)}>${this._tip.title}</span>`:""}
    `}_renderGroups(e){return li(e).map(t=>d`
      <div class="group">
        ${t.title?d`<h2>${t.title}</h2>`:""}
        <ul>${t.entries.map(i=>d`<li>${this._renderLink(i)}</li>`)}</ul>
      </div>`)}_renderTabs(){return d`
      <ul class="tabs">
        ${this._tabGroups().map(e=>d`<li>${e.title?this._renderGroupTab(e):this._renderLink(e.entries[0],!0)}</li>`)}
        <li>${this._renderPopup(this.texts.morePages,S,!1,!1,d`<span>${this.texts.morePages}</span>${C.down}`,this._renderGroups(this._rest))}</li>
      </ul>`}_tabGroups(){return li(this.entries).flatMap(function(e){return e.title?[e]:e.entries.map(function(t){return{entries:[t]}})})}_renderGroupTab(e){var t=e.entries.includes(this.current)&&this.current,i=t?e.title+": "+t.title:e.title,r=!!t&&this.loading;return this._renderPopup(e.title,i,!!t,r,d`
      ${t?d`<span class="group-name">${e.title}:</span><span class="title">${t.title}</span>`:d`<span class="title">${e.title}</span>`}
      ${r?d`<span class="spinner"></span>`:C.down}`,d`<ul>${e.entries.map(s=>d`<li>${this._renderLink(s)}</li>`)}</ul>`)}_renderPopup(e,t,i,r,s,o){return d`
      <bino-popup .label=${e}>
        <button slot="button" type="button" class="tab" title=${t}
          aria-current=${i?"true":S} aria-busy=${r?"true":S}>${s}</button>
        <div class="links" @click=${this._onLinkClick}>${o}</div>
      </bino-popup>`}_onLinkClick(e){e.target.closest("a")&&e.currentTarget.closest("bino-popup").close()}_renderLink(e,t){var i=e===this.current,r=i&&this.loading,s=j(this.query,e.params||[]),o=a=>this._showTip(a.currentTarget,e.title),u=()=>{this._tip=null};return d`
      <a class=${t?"tab":S} href=${e.path+(s?"?"+s:"")}
        aria-current=${i?"page":S} aria-busy=${r?"true":S} title=${t?e.title:S}
        @pointerenter=${o} @pointerleave=${u} @focus=${o} @blur=${u}>
        <span class="initials" aria-hidden="true">${zi(e.title)}</span>
        <span class="title ${this.folded?"hidden-text":""}">${e.title}</span>
        ${r?d`<span class="spinner"></span>`:""}
      </a>`}firstUpdated(){this._resize.observe(this.renderRoot.querySelector("nav"))}updated(){this._layout()}_layout(){this.tabs&&this._fitTabs(),this._placeMarker()}_fitTabs(){var e=this.renderRoot.querySelector(".tabs"),t=Array.from(e.children);t.forEach(function(f){f.hidden=!1}),e.style.setProperty("--room",e.clientWidth-t.at(-1).offsetWidth-Ee+"px");var i=t.map(function(f){return Math.ceil(f.getBoundingClientRect().width)+Ee}),r=t.pop(),s=e.clientWidth+Ee-i.pop(),o=t.findIndex(function(f){return f.querySelector(".tab[aria-current]")}),u=i.reduce(function(f,c){return f+c},0)<=e.clientWidth+Ee;o>=0&&(s-=i[o]);var a=!1;t.forEach(function(f,c){u||c===o||(a||=i[c]>s,s-=i[c],f.hidden=a)}),r.hidden=u;var m=this._tabGroups().filter(function(f,c){return t[c].hidden}).flatMap(function(f){return f.entries});(m.length!==this._rest.length||m.some((f,c)=>f!==this._rest[c]))&&(this._rest=m);var b=this.renderRoot.activeElement;b&&!b.offsetHeight&&ae()&&this.focusCurrent()}focusCurrent(){var e=Array.from(this.renderRoot.querySelectorAll("a, .tab")).filter(function(i){return i.offsetHeight}),t=e.find(function(i){return i.hasAttribute("aria-current")})||e[0];return t?.focus({preventScroll:!0}),!!t}_placeMarker(){var e=this.renderRoot.getElementById("marker"),t=this.renderRoot.querySelector(this.tabs?".tab[aria-current]":"a[aria-current]");e.hidden=!t||!t.offsetHeight,!e.hidden&&(e.style.left=t.offsetLeft+"px",e.style.top=t.offsetTop+"px",e.style.width=t.offsetWidth+"px",e.style.height=t.offsetHeight+"px",e.offsetTop,e.classList.add("placed"))}_showTip(e,t){var i=e.getBoundingClientRect();this._tip={title:t,place:{left:i.right+16+"px",top:i.top+i.height/2+"px"}}}_onKeydown(e){e.key==="Escape"&&(this._tip=null)}};customElements.define("bino-menu",vt);var _t=class extends M{static properties={at:{type:Number},count:{type:Number},locked:{type:Boolean},texts:{type:Object}};static styles=[q,L`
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
  `];render(){return d`
      ${this._renderButton(-1,C.previous,this.texts.previousPage,this.at>0)}
      <p role="status" aria-live="polite">${this.texts.pageOf(this.at+1,this.count)}</p>
      ${this._renderButton(1,C.next,this.texts.nextPage,this.at<this.count-1)}
    `}_renderButton(e,t,i,r){return d`<button type="button" class="icon-button" title=${i} aria-label=${i}
      aria-disabled=${r&&!this.locked?"false":"true"} @click=${()=>this._onClick(e)}>${t}</button>`}_onClick(e){this.dispatchEvent(new CustomEvent("bino-turn",{detail:e,bubbles:!0,composed:!0}))}};customElements.define("bino-pager",_t);var xt=class extends M{static properties={text:{type:String},late:{type:Boolean},texts:{type:Object}};static styles=[q,L`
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
  `];render(){return d`
      ${this.text?d`<span class="spinner"></span>`:""}
      <p role="status" aria-live="polite">${this.text}${this.late?" "+this.texts.late:""}</p>
      ${this.late?d`<button type="button" @click=${this._onCancel}>${this.texts.cancel}</button>`:""}
    `}_onCancel(){this.dispatchEvent(new CustomEvent("bino-cancel",{bubbles:!0,composed:!0}))}};customElements.define("bino-status",xt);var hi=["fluent","paged"],wt=class extends M{static properties={view:{type:String},small:{type:Boolean},texts:{type:Object}};static styles=[q,L`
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
  `];render(){return d`
      <div role="group" aria-label=${this.texts.view} style="--at: ${hi.indexOf(this.view)}">
        <span class="marker"></span>
        ${hi.map(e=>d`<button type="button" value=${e} title=${this.texts.views[e].label} aria-label=${this.texts.views[e].label}
          aria-pressed=${e===this.view?"true":"false"} @click=${()=>this._onClick(e)}>${C[e]}${this.small?"":d`<span>${this.texts.views[e].name}</span>`}</button>`)}
      </div>
    `}firstUpdated(){new ResizeObserver(()=>this._hideNames()).observe(this)}_hideNames(){var e=this.renderRoot.querySelector("div");e.classList.remove("tight");var t=Array.from(e.querySelectorAll("button span"));e.classList.toggle("tight",t.some(i=>i.offsetTop>=i.parentElement.clientHeight))}updated(e){this._hideNames(),!(!e.get("view")||window.matchMedia("(prefers-reduced-motion: reduce)").matches)&&this.renderRoot.querySelector(".marker").animate([{scale:"1 1"},{scale:"1.14 0.78",offset:.4},{scale:"1 1"}],{duration:280,easing:"ease-out"})}_onClick(e){e!==this.view&&this.dispatchEvent(new CustomEvent("bino-view",{detail:e,bubbles:!0,composed:!0}))}};customElements.define("bino-view-switch",wt);var O=window.__binoServeConfig||{},Te=O.menu||[],N=O.queryParams||[],Ke=O.missingParams||[],ne=O.invalidParams||[],ue=O.fixedParams||{},D=O.currentPath||"/",bi=O.currentURL||"/",pe=O.readAt,Ge=O.initialContextBase64||"",x=lt(document.documentElement.lang),di="bino-serve-folded",ui="bino-serve-view:"+O.id,pi=!!O.shell?.viewSwitch,Wi=1.7,ji={ArrowLeft:-1,ArrowUp:-1,PageUp:-1,Home:-1/0,ArrowRight:1,ArrowDown:1,PageDown:1,End:1/0},Vi='#side, bino-popup[open], bino-filters, input, textarea, select, [contenteditable], [role="menu"], [role="listbox"], [role="slider"]';function Y(){return window.location.pathname+window.location.search}function Re(n){return new URL(n,window.location.origin).pathname}function ce(n){return Te.find(function(e){return Re(e.path)===Re(n)})}function yt(n,e){return e?n+"?"+e:n}function Ki(n){var e=document.createElement("p");return e.textContent=n,e.outerHTML}function ci(n){try{return window.localStorage.getItem(n)}catch{return null}}function fi(n,e){try{window.localStorage.setItem(n,e)}catch{}}function mi(n){return new DOMParser().parseFromString(Wt(n),"text/html").querySelector("bn-context")}function gi(n){return n.composedPath().some(function(e){return e.matches?.(Vi)})}function Ye(n){return new Promise(function(e){setTimeout(e,n)})}function Pe(n,e,t){return Object.assign(new Error(n),{help:e,id:t})}async function vi(n,e){try{var t=await fetch(n,{headers:{"X-Requested-With":"bino-serve"},signal:e});return{response:t,text:await t.text()}}catch{throw Pe(x.noAnswer)}}async function Gi(n,e){await Promise.all(Array.from(n.querySelectorAll("bn-dataset[src], bn-datasource[src]"),async function(t){var i=await vi(t.getAttribute("src"),e);i.response.ok&&(t.textContent=i.text,t.removeAttribute("src"))}))}var $t=class extends M{static properties={narrow:{type:Boolean,reflect:!0},topbar:{type:Boolean,reflect:!0},stage:{type:Boolean,reflect:!0},folded:{type:Boolean,reflect:!0},sheetOpen:{type:Boolean,reflect:!0,attribute:"sheet-open"},chromeless:{type:Boolean,reflect:!0},_path:{state:!0},_query:{state:!0},_epoch:{state:!0},_loading:{state:!0},_busy:{state:!0},_covered:{state:!0},_loadingText:{state:!0},_late:{state:!0}};static styles=[q,L`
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
    :host([stage]) {
      grid: 'content' minmax(0, 1fr) 'dock' auto / minmax(0, 1fr);
    }
    :host([chromeless]) :is(#side, #bar, #top, #foot) {
      display: none;
    }
    #side, #bar, #top, #foot, #dock, #pager, bino-status {
      font: 15px/1.45 var(--bino-font-sans);
    }
    #side, #bar, #top, #foot, #dock, #pager {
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
    :is(#middle, .menu) > * {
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
    /* In a row of its own, so that it never covers the page or a message. */
    #dock {
      grid-area: dock;
      justify-self: center;
      z-index: 13; /* its menus open over the report and over a message */
      display: flex;
      gap: 4px;
      align-items: center;
      max-width: calc(100% - 20px);
      margin: 0 10px calc(18px + env(safe-area-inset-bottom, 0px));
      padding: 6px;
      border: 1px solid var(--bino-shell-line);
      border-radius: 16px;
      box-shadow: 0 14px 40px rgb(0 0 0 / 0.4);
    }
    #dock > * {
      flex: none;
    }
    #dock > #open-menu {
      flex: 0 1 auto;
      min-width: 0;
      max-width: 340px;
    }
    #dock .button {
      display: flex;
      gap: 8px;
      align-items: center;
      max-width: 100%;
      min-height: 44px;
      padding: 0 13px;
      border: 1px solid transparent;
      border-radius: 11px;
      font-weight: 600;
      white-space: nowrap;
    }
    #dock .button:is(:hover, [aria-expanded="true"]) {
      background: var(--bino-shell-soft);
    }
    #dock .button.error {
      border-color: var(--bino-shell-error);
    }
    #dock .required {
      margin-left: -5px;
      color: var(--bino-shell-error);
    }
    #dock .button .title {
      overflow: hidden;
      text-overflow: ellipsis;
    }
    #dock .button .spinner {
      width: 18px;
      height: 18px;
    }
    #dock .count {
      padding: 1px 7px;
      border-radius: 99px;
      background: var(--bino-shell-accent);
      color: var(--bino-shell-on-accent);
      font-size: 12px;
    }
    #dock .line {
      width: 1px;
      height: 26px;
      margin: 0 4px;
      background: var(--bino-shell-line);
    }
    :host([chromeless]) #dock .line {
      display: none;
    }
    .menu > :first-child {
      border-top: 0;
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
    :host([stage]) #outlet:not(.paged) {
      height: calc(100% - 16px); /* serve.css has this distance to the dock for .paged, a page casts a shadow there */
    }
    #outlet:focus-visible {
      outline-color: var(--bino-shell-on-canvas);
      outline-offset: -2px;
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
    :host([stage]) #frame > div {
      box-shadow: 0 4px 16px rgb(17 22 26 / 0.16); /* the one of a page in serve.css */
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
      background: var(--bino-shell-on-canvas);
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
    #content > #pager {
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
    #content:has(~ #foot) #pager {
      bottom: 14px; /* the footer keeps the distance to the edge of the screen */
    }
    #view {
      flex: 0 1000 auto; /* its texts go before a chip does */
      min-width: 84px;
      margin-left: auto;
    }
    :host([stage]) #view {
      flex: none;
      margin-left: 0;
    }
    bino-status {
      grid-area: content;
      place-self: start center;
      z-index: 12;
      margin-top: 16px;
      max-width: min(520px, 92%);
    }
    :host([stage]) bino-status[shown] {
      outline: 1px solid rgb(255 255 255 / 0.24); /* on a canvas that is as dark */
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
      #dock,
      #frame,
      #progress,
      #pager,
      #scrim,
      bino-status {
        display: none !important;
      }
    }
  `];constructor(){super(),this._messageEnd=this._messageEnd.bind(this),this._mq=window.matchMedia("(min-width: 1024px)"),this._syncMode(),this.chromeless=!1,this._path=D,this._query=window.location.search,this._epoch=0,this._badFilters=new Set,this._loading=!1,this._busy=!1,this._covered=!1,this._emptyPage={},this._loadingText="",this._late=!1,this._timers=[],this._load=null,this._next=null,this._view=pi&&/^(fluent|paged)$/.exec(ci(ui))?.[0]||O.shell?.view,this._pages=null,this._nextPages=null}render(){var e=ce(this._path),t=ei(N,this._query,ue,x),i=t.some(function(p){return p.changes}),r=new Set(t.map(function(p){return p.param})).size,s=e?e.title:x.notFoundTitle,o=this.narrow&&this.sheetOpen,u=this._pages?.count||0,a=pi&&u>1?d`
      <bino-view-switch id="view" .view=${this._view} .small=${this.narrow||this.stage} .texts=${x}></bino-view-switch>`:"",m=this._pages?.paged&&u>1?d`
      <bino-pager id="pager" .at=${this._pages.at} .count=${u} .locked=${this._covered} .texts=${x}></bino-pager>`:"",b=O.shell?.header||Ki(O.shell?.title||""),f=O.shell?.footer,c=this._loading&&e!==ce(D),k=d`
      <bino-filters ?hidden=${this.folded||!N.length} .row=${this.topbar} .params=${N} .query=${this._query}
        .pageQuery=${new URL(this._shownURL||bi,window.location.origin).search} .invalid=${ne} .fixed=${ue}
        .canReset=${i} .inMenu=${this.stage} .messageEnd=${this.stage&&this._messageEnd} .epoch=${this._epoch} .texts=${x}></bino-filters>`,y=d`
      <p id="read-at" ?hidden=${this.folded||!pe}>${pe?d`${x.readAt} <time datetime=${pe}>${new Date(pe).toLocaleString(x.locale,{dateStyle:"medium",timeStyle:"short"})}</time>`:""}</p>`,P=N.some(p=>!ue[p.name]&&ye(p,this._query)),T=P||ne.length||N.some(p=>this._badFilters.has(p.name))?x.badFilter:N.some(p=>p.optionsFailed)?x.optionsFailed:"",A=this.stage?d`
      <h1 class="hidden-text" tabindex="-1">${s}</h1>
      <aside id="dock" aria-label=${x.sidebar} ?hidden=${this.chromeless&&u<2}>
        <bino-popup id="open-menu" dock .messageEnd=${this._messageEnd} .label=${x.menu} ?hidden=${this.chromeless}>
          <button slot="button" type="button" class="button" title=${s} aria-label="${x.menu}: ${s}" aria-busy=${c?"true":S}>
            ${c?d`<span class="spinner"></span>`:C.menu}<span class="title">${s}</span></button>
          <div class="menu">
            <bino-markup place="header" .markup=${b}></bino-markup>
            <bino-menu .entries=${Te} .current=${e} .loading=${c} .query=${this._query} .texts=${x}></bino-menu>
            ${y}
            <bino-markup id="footer" ?hidden=${!f} .markup=${f}></bino-markup>
          </div>
        </bino-popup>
        ${N.length?d`
          <bino-popup id="filter-menu" dock .messageEnd=${this._messageEnd} .label=${x.filters}>
            <button slot="button" type="button" class="button ${T?"error":""}" aria-label=${x.openFilters(r)} aria-describedby=${T?"filter-problem":S}>
              ${C.filter}<span>${x.filters}</span>${P?d`<span class="required">*</span>`:""}${r?d`<span class="count">${r}</span>`:""}</button>
            <div class="menu">${k}</div>
          </bino-popup>
          <span id="filter-problem" hidden>${T}</span>`:""}
        ${m?d`<span class="line"></span>${m}`:""}
        ${a?d`<span class="line"></span>${a}`:""}
      </aside>`:this.topbar?d`
      <header id="top">
        <h1 class="hidden-text" tabindex="-1">${s}</h1>
        <div id="routes">
          <bino-markup place="header" line .markup=${b}></bino-markup>
          <bino-menu tabs .entries=${Te} .current=${e} .loading=${c} .query=${this._query} .texts=${x}></bino-menu>
          ${a}
        </div>
        ${k}
      </header>`:d`
      <aside id="side" aria-label=${x.sidebar} role=${this.narrow?"dialog":S} aria-modal=${this.narrow?"true":S}
        ?inert=${this.narrow&&!this.sheetOpen}>
        <div id="head">
          <bino-markup place="header" ?hidden=${this.folded} .markup=${b}></bino-markup>
          <button id="fold" type="button" class="icon-button" ?hidden=${this.narrow}
            aria-controls="side" aria-expanded=${this.folded?"false":"true"} title=${this.folded?x.unfold:x.fold}
            aria-label=${this.folded?x.unfold:x.fold} @click=${()=>this._setFolded(!this.folded)}>${C.sidebar}</button>
          <button id="close" type="button" class="icon-button" ?hidden=${!this.narrow} aria-label=${x.close} @click=${this._closeSheet}>${C.close}</button>
        </div>
        <div id="middle">
          <bino-menu .entries=${Te} .current=${e} .loading=${c} .query=${this._query}
            .folded=${this.folded} .texts=${x}></bino-menu>
          ${k}
          <div id="open-filters" ?hidden=${!this.folded||!N.length}>
            <button type="button" class="icon-button" title=${x.openFilters(0)} aria-label=${x.openFilters(r)}
              @click=${this._openFilters}>${C.filter}${r?d`<span class="count">${r}</span>`:""}</button>
          </div>
          ${y}
        </div>
        <bino-markup id="footer" ?hidden=${this.folded||!f} .markup=${f}></bino-markup>
      </aside>
      <header id="bar" ?inert=${o}>
        <button id="open-sheet" type="button" class="icon-button" ?hidden=${!this.narrow} aria-haspopup="dialog" aria-controls="side"
          aria-expanded=${this.sheetOpen?"true":"false"} aria-label=${x.openSheet} @click=${this._openSheet}>${C.menu}</button>
        <h1 tabindex="-1">${s}</h1>
        ${this.narrow?a:""}
        <bino-chips ?hidden=${!t.length} .chips=${t} .texts=${x}></bino-chips>
        ${this.narrow?"":a}
      </header>`;return d`
      ${A}
      <main id="content" ?inert=${o}>
        <div id="outlet" aria-busy=${this._loading?"true":"false"} ?inert=${this._covered}><slot></slot></div>
        <div id="frame" class=${this._covered?"shown":""} aria-hidden="true"><div style=${Ie(this._emptyPage)}></div></div>
        ${this._busy?d`<div id="progress" aria-hidden="true"></div>`:""}
        ${this.stage?"":m}
      </main>
      ${this.topbar&&(f||pe)?d`
        <footer id="foot">
          <bino-markup id="footer" line ?hidden=${!f} .markup=${f}></bino-markup>
          ${y}
        </footer>`:""}
      <bino-status ?shown=${!!this._loadingText} .text=${this._loadingText} .late=${this._late} .texts=${x}></bino-status>
      <div id="scrim" @click=${this._closeSheet}></div>
    `}firstUpdated(){this._outlet=this.renderRoot.getElementById("outlet"),this._fit=Qt(this._outlet,()=>this.stage?Wi:1),this._notPrinted=document.createElement("div"),this._notPrinted.className="bino-not-printed",this.prepend(this._notPrinted),this._pageIsShown(),this._mq.addEventListener("change",this._syncMode.bind(this)),document.addEventListener("keydown",this._onKeydown.bind(this)),this.addEventListener("bino-change",this._onChange.bind(this)),this.addEventListener("bino-reset",this._onReset.bind(this)),this.addEventListener("bino-bad",this._onBad.bind(this)),this.addEventListener("bino-cancel",this._cancelLoad.bind(this)),this.addEventListener("bino-turn",e=>this._turn(e.detail)),this.addEventListener("bino-view",e=>this._setView(e.detail)),this._outlet.addEventListener("touchstart",this._onTouchStart.bind(this),{passive:!0}),this._outlet.addEventListener("touchend",this._onTouchEnd.bind(this),{passive:!0}),this._initContent()}_pageIsShown(){this._shownURL=Y(),this._shownEntry=history.state,this._path=D,this._query=window.location.search,this._loading=!1,this.chromeless=!Te.length&&!N.length,this.requestUpdate()}_syncMode(){this.narrow=!this._mq.matches,this.sheetOpen=!1,this.topbar=!this.narrow&&O.shell?.layout==="topbar",this.stage=!this.narrow&&O.shell?.layout==="stage",this.folded=!this.narrow&&!this.topbar&&!this.stage&&!!ci(di),this._pages&&this._pages.paged!==this._isPaged(this._pages)&&this._layOut(),this._drawWell()}_isPaged(e){return this._view==="paged"&&e.count>(this.stage?0:1)}_setFolded(e){this.folded=e,fi(di,e?"1":"")}async _openFilters(){this._setFolded(!1),await this.updateComplete,this.renderRoot.getElementById("fold").focus()}async _openSheet(){this.sheetOpen=!0,await this.updateComplete,this.renderRoot.getElementById("close").focus()}async _closeSheet(){this.sheetOpen&&(this.sheetOpen=!1,await this.updateComplete,this.renderRoot.getElementById("open-sheet").focus())}_onKeydown(e){e.key==="Escape"&&this._closeSheet();var t=ji[e.key];!t||!this._pages?.paged||this.sheetOpen||e.defaultPrevented||e.ctrlKey||e.metaKey||e.altKey||e.shiftKey||gi(e)||(e.preventDefault(),this._turn(t,e.repeat))}_onTouchStart(e){var t=e.touches.length===1&&!(window.visualViewport?.scale>1.05)&&!gi(e);this._touch=t?{x:e.touches[0].clientX,y:e.touches[0].clientY}:null}_onTouchEnd(e){if(this._touch){var t=e.changedTouches[0].clientX-this._touch.x,i=e.changedTouches[0].clientY-this._touch.y;this._touch=null,Math.abs(t)>=50&&Math.abs(t)>2*Math.abs(i)&&this._turn(t<0?1:-1)}}_turn(e,t){var i=this._pages;if(!(!i?.paged||this._covered)){var r=Math.max(0,Math.min(i.count-1,i.at+e));if(r!==i.at&&(i.show(r),this.requestUpdate(),!this._load?.isBack)){var s=Y()+xe(r);t?history.replaceState(history.state,"",s):(history.pushState(history.state+1,"",s),this._shownEntry=history.state)}}}_setView(e){this._view=e,fi(ui,e),this._layOut(),this._drawWell()}_drawWell(){this.stage&&this._pages?.paged&&!this._load&&this._pages.report.querySelector(".bino-scaled")&&this._loadContent(this._shownURL,!0,0)}_messageEnd(){var e=[this.renderRoot.querySelector("bino-status[shown]"),this.querySelector(".bino-missing-params-banner")];return Math.max(69,...e.map(function(t){return t?t.getBoundingClientRect().bottom:0}))}_layOut(){this._nextPages?.setPaged(this._isPaged(this._nextPages));var e=this._pages;this._isPaged(e)&&(e.at=e.mostIn(this._outlet.getBoundingClientRect())),e.setPaged(this._isPaged(e)),this._showPages(e),e.paged||this._scrollToPage(e.at),this._syncAddress(),e.drawRest()}_showPages(e){this._pages=e,this._outlet.classList.toggle("paged",!!e?.paged),this._fit.rebind(),this._updateNotPrinted(),this.requestUpdate()}_updateNotPrinted(){var e=this._pages?.waiting;this._notPrinted.textContent=e?x.notPrinted(e,this._pages.count):""}_syncAddress(){var e=this._pages;if(!(!e||this._view!=="paged"||this._load?.isBack)){var t=window.location.hash;(/^#page=/.test(t)?t!==xe(e.at):e.pageOf(t)!==e.at)&&history.replaceState(history.state,"",Y()+xe(e.at))}}_scrollToPage(e){var t=this._pages.element(e);if(t){var i=parseFloat(getComputedStyle(this._pages.report).paddingTop);this._outlet.scrollTop+=t.getBoundingClientRect().top-this._outlet.getBoundingClientRect().top-i}}_initContent(){if(this._started=jt(),O.error){this._showPageError(O.error);return}if(Ke&&Ke.length>0){document.readyState==="loading"?document.addEventListener("DOMContentLoaded",this._showMissingParamsMessage.bind(this)):this._showMissingParamsMessage();return}this._started=this._started.then(this._injectInitialContent.bind(this))}_injectInitialContent(){if(Ge){var e=mi(Ge);Ge=null;var t=window.location.hash,i=this._takePages(e);i.at=i.pageOf(t),i.setPaged(this._isPaged(i)),this._shownReport().replaceWith(e),this._showPages(i),this._load||this._syncAddress(),i.paged?i.drawRest():t&&oe(e).then(()=>{i===this._pages&&!i.paged&&!this._outlet.scrollTop&&this._scrollToPage(i.at)})}}_takePages(e){return new We(e,()=>{this._updateNotPrinted(),this.stage&&this._fit.rebind()})}_addBanner(e){var t=document.createElement("div");return t.className="bino-missing-params-banner",t.setAttribute("role","alert"),He(d`
      <div class="bino-missing-icon">⚠</div>
      <div class="bino-missing-text">${e}</div>`,t),this.prepend(t),this._outlet.scrollTop=0,t}_removeBanners(){this.querySelectorAll(".bino-missing-params-banner").forEach(function(e){e.remove()})}_clearPage(){this.querySelectorAll("bn-context").forEach(function(e){e.remove()}),this._removeBanners(),this._pages?.stop(),this._showPages(null)}_showMissingParamsMessage(){this._clearPage(),this._addBanner(d`
      <strong>${ne.length?x.refusedTitle(ne.length):x.missingTitle}</strong>
      ${ne.map(function(e){var t=N.find(function(i){return i.name===e.name});return d`<p>${x.refused(Ae(t),e.value)} ${e.reason}</p>`})}
      ${Ke.length>ne.length?d`<p>${x.fillIn[0]} <span class="required">*</span> ${x.fillIn[1]}</p>`:""}`)}_showPageError(e){this._clearPage(),this._addBanner(d`
      ${e.status===404?d`<strong>${x.notFoundTitle}</strong><p>${x.notFound} ${x.chooseInMenu}</p>`:d`<strong>${x.failedTitle}</strong><p>${x.failed} ${x.tryLater}</p>`}
      <p>${x.errorID(e.id)}</p>`)}_onChange(e){this._apply(e.detail.changes,e.detail.wait)}_onBad(e){var{name:t,isBad:i}=e.detail;this._badFilters.has(t)!==i&&(i?this._badFilters.add(t):this._badFilters.delete(t),this.requestUpdate())}_onReset(){this._epoch++,this._apply(ti(N,ue),0)}async _apply(e,t){var i=we(N.flatMap(I),this._query,e),r=yt(D,i),s=document.activeElement!==document.body;if(this._path!==D){this._query=i;var o=new URL(this._load.url,window.location.origin),u=ce(this._path)?.params||[];i=we(u,o.search,e),i!==j(o.search,u)&&this._loadContent(yt(o.pathname,i),!0,t)}else N.some(function(a){return!ue[a.name]&&ye(a,i)})?(this._stopLoad(),this._endFeedback(),this._loading=!1,this._path=D,this._query=i):r===this._shownURL&&!O.error?(this._load&&this._cancelLoad(),this._query=i):r!==this._load?.url&&this._loadContent(r,!0,t);await this.updateComplete,await Promise.all(Array.from(this.renderRoot.querySelectorAll("bino-chips, bino-filters"),function(a){return a.updateComplete})),s&&document.activeElement===document.body&&this._focusStart()}_follow(e,t,i){if(this._closeSheet(),this.renderRoot.getElementById("open-menu")?.close(),e!==ce(D)){var r=new URLSearchParams(t),s=N.map(I).filter(function(a){return r.has(a[0])||r.has(a[1])}).flat(),o=(e.params||[]).filter(function(a){return!r.has(a)&&!s.includes(a)});t=[j(this._query,o),r.toString()].filter(Boolean).join("&")}var u=yt(e.path,t.replace(/^\?/,""));i&&u===this._shownURL&&!this._load&&!O.error?window.location.hash=i:this._navigateTo(u,i)}_navigateTo(e,t){this._loadContent(e,!0,void 0,t)}async _loadContent(e,t,i,r=""){this._load||(this._focused=ze()),this._stopLoad();var s=new AbortController;this._load={stop:s,url:e,isBack:!t};var o=Re(e)===Re(D);this._showTarget(e,o),this._startFeedback(e,o);var u=this,a=function(){return r||(o&&u._pages?.paged?xe(u._pages.at):"")},m=function(f){return f.pageOf(t?a():window.location.hash)};try{if(i&&await Ye(i),s.signal.aborted)return;if(O.error){this._loadWhole(e,t,r);return}var b=await this._fetchPage(e,s.signal,!0);if(s.signal.aborted)return;if(b.config.version!==O.version){this._loadWhole(e,t,a());return}if(b.report&&(await Gi(b.report,s.signal),await this._drawHidden(b.report,m,s.signal),s.signal.aborted))return}catch(f){if(s.signal.aborted)return;console.error("bino: navigation failed",f),this._cancelLoad(),this._showLoadError(f);return}Ke=b.config.missingParams||[],ne=b.config.invalidParams||[],ue=b.config.fixedParams||{},N=b.config.queryParams||[],D=b.config.currentPath||D,pe=b.config.readAt,document.documentElement.lang=b.language,x=lt(b.language),b.report?(this._shownReport()||this._closeSheet(),r=t?a():window.location.hash,this._swap(o&&t),!this._pages.paged&&r&&this._scrollToPage(this._pages.at)):(r="",this._showMissingParamsMessage()),t&&e!==Y()&&history.pushState(history.state+1,"",e+r),document.title=b.title,this._load=null,this._syncAddress(),this._endFeedback(),this._pageIsShown(),(i===void 0||!o)&&this._epoch++,this._restoreFocus(),this._drawWell()}_loadWhole(e,t,i){var r=this;this._load.stop.signal.addEventListener("abort",function(){window.stop()}),window.addEventListener("pagehide",function(){r._load=null,r._giveUp()},{once:!0}),t&&e!==Y()?window.location.assign(e+i):window.location.reload()}async _fetchPage(e,t,i){var{response:r,text:s}=await vi(e,t),o=r.headers.get("Retry-After");if(i&&r.status===503&&o&&o<=30)return await Ye(o*1e3),this._fetchPage(e,t,!1);if(r.status===429)throw Pe(x.tooMany,o>0?x.tryIn(o):x.tryLater);var u=new DOMParser().parseFromString(s,"text/html"),a=u.getElementById("bino-serve-config")?.textContent||"",m=a.match(/window\.__binoServeConfig\s*=\s*(\{[\s\S]*\})\s*;?\s*$/);if(!m)throw Pe(r.ok?x.noReportPage:x.status(r.status));var b=JSON.parse(m[1]);if(b.error)throw b.error.status===404?Pe(x.notFound,x.chooseInMenu,b.error.id):Pe(x.failed,x.tryLater,b.error.id);return{config:b,title:u.title,language:u.documentElement.lang,report:mi(b.initialContextBase64)}}_shownReport(){return this.querySelector("bn-context:not(.bino-next, .bino-old)")}async _drawHidden(e,t,i){if(await Promise.race([this._started,Ye(2e3)]),!i.aborted){Ge="";var r=this._shownReport();this._oldSeparator=r&&r.getAttribute("group-separator"),this._mustCover=!!r&&this._oldSeparator!==e.getAttribute("group-separator"),this._mustCover&&(this._covered=this._measurePage(),O.shell?.layout==="stage"&&(this._pages?.drawAgain(),this._fit.rebind()),r.removeAttribute("group-separator")),this._pages?.stop();var s=this._nextPages=this._takePages(e);s.at=t(s),s.setPaged(this._isPaged(s)),e.classList.add("bino-next"),e.inert=!0,this._next=e,this._paper=document.createElement("style"),this._paper.textContent=Array.from(document.querySelectorAll("style[data-bn-page-size]"),function(u){return u.textContent}).pop()||"",e.append(this._paper),this._notPrinted.after(e),this._fit.rebind();var o=()=>Promise.all([oe(e,i),this.stage&&s.paged&&Promise.race([s.drawCurrent(),Ye(2e3)])]);for(await o();s.paged&&s.at!==t(s)&&!i.aborted;)s.show(t(s)),await o()}}_swap(e){var t=this._next,i=this._shownReport(),r=this._outlet,s=e?r.scrollTop:0,o=i&&i.getBoundingClientRect().top,u=this._pages?.paged&&i?.offsetHeight;if(this._next=null,this._paper.remove(),this._removeBanners(),t.classList.remove("bino-next"),t.inert=!1,i&&this._covered)i.remove();else if(i){i.classList.add("bino-old"),i.inert=!0;var a=this._fit;setTimeout(function(){i.remove(),a.rebind()},200)}if(this._showPages(this._nextPages),this._nextPages=null,this._pages.drawRest(),r.scrollTop=s,i){var m=o-r.getBoundingClientRect().top+r.scrollTop;i.style.top=m+"px",i.style.height=(u||Math.max(0,Math.max(t.offsetHeight,r.clientHeight)-m))+"px"}}_showTarget(e,t){this._path=t?D:Re(e),t&&(this._query=new URL(e,window.location.origin).search),this._loading=!0}_startFeedback(e,t){var i=this,r=ce(e)?.title;this._timers.forEach(clearTimeout),this._loadingText="",this._late=!1,this._mustCover=!1,this._timers=[setTimeout(function(){i._busy=!0,i._covered=(!t||i._mustCover)&&i._measurePage();var s=i._shownReport();s&&s.classList.toggle("bino-pale",!i._covered)},100),setTimeout(function(){i._loadingText=x.loading(r)},600),setTimeout(function(){i._late=!0},3e3)]}_endFeedback(){this._timers.forEach(clearTimeout),this._busy=!1,this._covered=!1,this._loadingText="",this._late=!1;var e=this._shownReport();e&&e.classList.remove("bino-pale")}_measurePage(){var e=this._pages?.paged?".bino-current":"bn-layout-page",t=Array.from(this.querySelectorAll("bn-context:not(.bino-next, .bino-old) > "+e),function(s){var o=s.getBoundingClientRect();if(!s.matches(".bino-draws"))return o;var u=s.style.getPropertyValue("--bino-fit-scale");return new DOMRect(o.x+o.width*(1-u)/2,o.y,o.width*u,o.height*u)}),i=this._outlet.getBoundingClientRect(),r=t.find(function(s){return s.bottom>i.top});return r?(this._emptyPage={top:t[0].top-i.top+this._outlet.scrollTop+"px",left:r.left-i.left+"px",width:r.width+"px",height:r.height+"px"},!0):!1}_stopLoad(){if(this._load&&(this._load.stop.abort(),this._load=null,this._next)){this._next.remove(),this._next=null,this._nextPages.stop(),this._nextPages=null,this._pages?.drawRest();var e=this._shownReport();if(e){this._oldSeparator&&e.setAttribute("group-separator",this._oldSeparator);var t=document.createComment("");e.append(t),t.remove()}this._fit.rebind()}}async _giveUp(){if(this._stopLoad(),this._endFeedback(),this._path=D,this._query=new URL(this._shownURL,window.location.origin).search,this._loading=!1,this._mustCover){if(this._covered=this._measurePage(),await oe(this._shownReport()),this._load)return;this._covered=!1}this._restoreFocus()}async _restoreFocus(){await this.updateComplete,!(!ae()||document.activeElement!==document.body)&&(this._focused.focus({preventScroll:!0}),this._focused!==document.body&&document.activeElement===document.body&&this._focusStart())}_focusStart(){if(!(this.topbar&&this.renderRoot.querySelector("bino-menu").focusCurrent())){if(this.stage){(this.renderRoot.querySelector("#dock [open] > .button")||this.renderRoot.querySelector("#dock .button")).focus({preventScroll:!0});return}this.renderRoot.querySelector(this.sheetOpen?"#close":"h1").focus({preventScroll:!0})}}_cancelLoad(){if(this._giveUp(),this._shownURL!==Y()){var e=this._shownEntry-history.state;e?history.go(e):history.replaceState(history.state,"",this._shownURL)}}_onPopState(){if(this._shownURL!==Y()){this._loadContent(Y(),!1);return}history.state===null&&history.replaceState(this._shownEntry+1,"");var e=history.state!==this._shownEntry;this._shownEntry=history.state,this._load?.isBack&&this._giveUp(),e&&this._showPlace(window.location.hash),this._syncAddress()}_showPlace(e){var t=this._pages;t&&(t.paged?(t.show(t.pageOf(e)),this.requestUpdate()):/^#page=/.test(e)&&this._scrollToPage(t.pageOf(e)))}_showLoadError(e){this._loadError&&this._loadError.remove(),this._loadError=this._addBanner(d`
      <strong>${x.loadFailedTitle}</strong>
      <p>${e.message} ${e.help||x.tryAgain}</p>
      ${e.id?d`<p>${x.errorID(e.id)}</p>`:""}
      <p>${x.notChanged}</p>`)}};customElements.define("bino-serve-shell",$t);document.addEventListener("click",function(n){if(!(n.defaultPrevented||n.button||n.metaKey||n.ctrlKey||n.shiftKey||n.altKey)){var e=n.composedPath().find(function(o){return o.matches?.("a[href]")});if(!(!e||(e.getAttribute("target")||"_self")!=="_self")){var t=e.getAttribute("href");if(!(!t||t.startsWith("http")||t.startsWith("//")||t.startsWith("#"))){var i=new URL(t,window.location.origin),r=ce(i.pathname),s=document.querySelector("bino-serve-shell");r&&s&&(n.preventDefault(),s._follow(r,i.search,i.hash))}}}});window.addEventListener("popstate",function(){var n=document.querySelector("bino-serve-shell");n&&n._onPopState()});O.error||history.replaceState(history.state||0,"",bi+window.location.hash);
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
