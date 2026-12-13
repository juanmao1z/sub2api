/** Unique anchors in the pinned Kedaya account forms. Only the assembled copies are patched. */
export function customOpenAIEndpoint(raw) {
  try {
    const url = new URL(raw.trim());
    return ['http:', 'https:'].includes(url.protocol) && url.hostname.toLowerCase().replace(/\.$/, '') !== 'api.openai.com';
  } catch {
    return false;
  }
}

export function resetError(enabled, windows) {
  if (!enabled) return '';
  const selected = windows.filter(([active]) => active);
  if (!selected.length) return 'conditionRequired';
  return selected.some(([, value]) => !Number.isFinite(value) || value < 0.1 || value > 100) ? 'thresholdInvalid' : '';
}

export function writeResetWindow(extra, window, selected, draft) {
  extra[`auto_reset_credit_${window}_disabled`] = !selected;
  const key = `auto_reset_credit_${window}_threshold`;
  if (Number.isFinite(draft) && draft >= 0.1 && draft <= 100) extra[key] = draft / 100;
  else if (!(Number.isFinite(extra[key]) && extra[key] >= 0.001 && extra[key] <= 1)) delete extra[key];
}

export function adaptAccounts(patch) {
  const edit = 'assets/EditAccountModal-UkMX8RL-.js';
  const create = 'assets/CreateAccountModal-DaWogXSz.js';
  const bulk = 'assets/BulkEditAccountModal-DyTd9cD_.js';
  const models = 'assets/ModelWhitelistSelector.vue_vue_type_script_setup_true_lang-CHKSL9mn.js';
  const useKey = 'assets/UseKeyModal.vue_vue_type_script_setup_true_lang-C-nxzmoV.js';
  const tier = 'openai_ignore_default_service_tier_downgrade';
  const title = 'admin.accounts.openai.ignoreDefaultServiceTierDowngrade';
  const reset = 'admin.accounts.autoResetCredit.';
  const billingReason = 'v0.2.29: edit the default service tier override for OpenAI API-key accounts.';
  const resetReason = 'v0.2.29: edit and validate independent reset-credit windows for eligible OAuth accounts.';
  const modelReason = 'v0.2.29: offer GPT-6.3 Astra with the Sol/Astra reasoning variants.';
  patch(models, '"gpt-6-astra","gpt-6.1-sol"', '"gpt-6-astra","gpt-6.3-astra","gpt-6.1-sol"', modelReason);
  patch(models, '{label:"GPT-6.1 Sol"', '{label:"GPT-6.3 Astra",from:"gpt-6.3-astra",to:"gpt-6.3-astra",color:"bg-orange-100 text-orange-700 hover:bg-orange-200 dark:bg-orange-900/30 dark:text-orange-400"},{label:"GPT-6.1 Sol"', modelReason);
  patch(useKey, '"gpt-6.1-sol":{name:', '"gpt-6.3-astra":{name:"GPT-6.3 Astra",limit:{context:105e4,output:128e3},options:{store:!1},variants:{low:{},medium:{},high:{},xhigh:{},max:{}}},"gpt-6.1-sol":{name:', modelReason);

  // Use the same switch, expandable row and localization as the adjacent billing setting.
  for (const form of [create, edit]) {
    const creating = form === create;
    const ref = creating ? 'v' : 'y';
    const computed = creating ? 'M' : 'w';
    const watch = creating ? 've' : '$a';
    const url = creating ? 'J' : 'z';
    const render = creating ? 'i' : 'n';
    const translate = creating ? 'a(t)' : 't(a)';
    const row = creating ? 'F' : 'q';
    const toggle = creating ? 'G' : 'A';
    const isAPIKey = creating ? 'o.type==="apikey"&&h.value==="apikey"' : 'u.account?.type==="apikey"';
    const openRow = creating ? 'd(),T' : 'r(),R';
    const comment = creating ? 'y' : 'b';
    const refs = creating ? 'Qt=v(!1),' : 'Oe=y(!1),';
    patch(form, refs, `${refs}tierOverride=${ref}(false),customEndpoint=${computed}(()=>(${customOpenAIEndpoint})(${url}.value)),stopTierWatch=${watch}(${url},()=>{tierOverride.value=false},{flush:"sync"}),`, billingReason);
    const start = `${render}(${row},{label:${translate}("admin.accounts.openai.longContextBilling")`;
    const hint = `${translate}("${title}Desc")+(customEndpoint.value&&!tierOverride.value?" "+${translate}("${title}CustomBaseUrlHint"):"")`;
    const label = `${translate}("${title}")`;
    const switchNode = `${render}(${toggle},{modelValue:tierOverride.value,disabled:!customEndpoint.value,"aria-label":${label},"onUpdate:modelValue":v=>tierOverride.value=v,"data-testid":"openai-ignore-default-service-tier-downgrade-toggle"},null,8,["modelValue","disabled","aria-label"])`;
    const tierRow = `${openRow}(${row},{key:"tier-override",label:${label},hint:${hint},on:tierOverride.value},{control:c(()=>[${switchNode}]),_:1},8,["label","hint","on"])`;
    patch(form, start, `(${isAPIKey})?(${tierRow}):${comment}("",true),${start}`, billingReason);
  }
  patch(create, 'Qt.value=!1,go.value=!1', 'Qt.value=!1,tierOverride.value=false,go.value=!1', billingReason);
  patch(create, 'e.openai_long_context_billing_enabled=Qt.value,', `e.openai_long_context_billing_enabled=Qt.value,o.type==="apikey"&&h.value==="apikey"&&customEndpoint.value&&tierOverride.value?e.${tier}=true:delete e.${tier},`, billingReason);
  patch(edit, 'te.value=""};async function ns()', `te.value="",tierOverride.value=l.platform==="openai"&&l.type==="apikey"&&customEndpoint.value&&l.extra?.${tier}===true};async function ns()`, billingReason);
  patch(edit, 'sa.value==="auto"?delete o.openai_compact_mode', `p.account.type==="apikey"&&customEndpoint.value&&tierOverride.value?o.${tier}=true:delete o.${tier},sa.value==="auto"?delete o.openai_compact_mode`, billingReason);

  // Bulk updates merge extra on the server. Omit the flag unless the administrator selects this field.
  patch(bulk, 'Y=d(!1),X=d(!1)', 'Y=d(!1),applyTier=d(false),tierOverride=d(false),X=d(!1)', billingReason);
  patch(bulk, 'Y.value=!1,X.value=!1', 'Y.value=!1,applyTier.value=false,tierOverride.value=false,X.value=!1', billingReason);
  patch(bulk, '||Y.value&&L.value||', '||Y.value&&L.value||applyTier.value&&ce.value||', billingReason);
  patch(bulk, 'if(p){const c=I();', `if(applyTier.value&&ce.value)I().${tier}=tierOverride.value;if(p){const c=I();`, billingReason);
  const bulkAnchor = 'L.value?(m(),V(x,{key:1,label:a(e)("admin.accounts.openai.imageSizeTiers';
  const applySwitch = `o(p,{modelValue:applyTier.value,"onUpdate:modelValue":v=>applyTier.value=v,"aria-label":a(e)("${title}"),id:"bulk-edit-openai-ignore-default-service-tier-downgrade-enabled"},null,8,["modelValue","aria-label"])`;
  const valueSwitch = `o(j,{modelValue:tierOverride.value,"onUpdate:modelValue":v=>tierOverride.value=v,disabled:!applyTier.value,"aria-label":a(e)("${title}"),"data-testid":"bulk-edit-openai-ignore-default-service-tier-downgrade-toggle"},null,8,["modelValue","disabled","aria-label"])`;
  const bulkRow = `V(x,{key:"tier-override",label:a(e)("${title}"),hint:a(e)("${title}Desc"),on:applyTier.value},{leading:t(()=>[${applySwitch}]),control:t(()=>[${valueSwitch}]),_:1},8,["label","hint","on"])`;
  patch(bulk, bulkAnchor, `ce.value?(m(),${bulkRow}):v("",true),${bulkAnchor}`, billingReason);

  patch(edit, 'Qa=y(100),Ya=y(100)', 'Qa=y(100),Ya=y(100),use5h=y(true),use7d=y(true)', resetReason);
  patch(edit, 'Qa.value=typeof(s==null?void 0:s.auto_reset_credit_5h_threshold)', 'use5h.value=s?.auto_reset_credit_5h_disabled!==true,use7d.value=s?.auto_reset_credit_7d_disabled!==true,Qa.value=typeof(s==null?void 0:s.auto_reset_credit_5h_threshold)', resetReason);
  patch(edit, 'if(Oe.value&&[Qa.value,Ya.value].some(_=>!Number.isFinite(_)||_<.1||_>100)){S.showError(a("admin.accounts.autoResetCredit.thresholdInvalid"));return}', `const resetIssue=(${resetError})(p.account.platform==="openai"&&p.account.type==="oauth"&&!Y.value&&Oe.value,[[use5h.value,Qa.value],[use7d.value,Ya.value]]);if(resetIssue){S.showError(a("${reset}"+resetIssue));return}`, resetReason);
  const oldSummary = '`${t(a)("admin.accounts.autoResetCredit.threshold5h")} ${Qa.value}% · ${t(a)("admin.accounts.autoResetCredit.threshold7d")} ${Ya.value}%`';
  patch(edit, oldSummary, '[use5h.value&&`${t(a)("admin.accounts.autoResetCredit.threshold5h")} ${Qa.value}%`,use7d.value&&`${t(a)("admin.accounts.autoResetCredit.threshold7d")} ${Ya.value}%`].filter(Boolean).join(" · ")', resetReason);
  for (const [window, value] of [['5h', 'Qa'], ['7d', 'Ya']]) {
    const input = `n(f,{modelValue:${value}.value,"onUpdate:modelValue"`;
    const label = `t(a)("${reset}condition${window}")`;
    const condition = `n(A,{modelValue:use${window}.value,"onUpdate:modelValue":v=>use${window}.value=v,disabled:!Oe.value,"aria-label":${label},"data-testid":"auto-reset-credit-${window}-condition"},null,8,["modelValue","disabled","aria-label"])`;
    patch(edit, input, `d("label",{class:"flex items-center gap-2"},[${condition},x(m(${label}),1)]),${input}`, resetReason);
    const disabled = `disabled:!Oe.value,"data-testid":"auto-reset-credit-${window}-threshold"`;
    patch(edit, disabled, disabled.replace('!Oe.value', `!Oe.value||!use${window}.value`), resetReason);
  }
  patch(edit, 'o.auto_reset_credit_5h_threshold=Qa.value/100,o.auto_reset_credit_7d_threshold=Ya.value/100', `(${writeResetWindow})(o,"5h",use5h.value,Qa.value),(${writeResetWindow})(o,"7d",use7d.value,Ya.value)`, resetReason);
  patch(edit, 'if(!await Cs(async()=>{await jl(l,e)}))', 'delete e.extra.codex_auto_reset_credit_state;if(!(p.account.platform==="openai"&&p.account.type==="oauth"&&!Y.value)){for(const k of ["enabled","5h_disabled","7d_disabled","5h_threshold","7d_threshold"])delete e.extra["auto_reset_credit_"+k]}if(!await Cs(async()=>{await jl(l,e)}))', resetReason);

  for (const [file, labels] of [
    ['assets/index-CBktiZWc.js', ['Ignore upstream default service tier downgrade', 'Custom URLs only. Keep outbound Fast / Ultrafast billing when a relay reports default. Explicit flex downgrades still apply.', 'Enable only for relays that report default regardless of the actual tier.', 'Trigger on 5h', 'Trigger on 7d', 'Select at least one automatic reset condition.']],
    ['assets/index-CQ7j9I5A.js', ['忽略上游 default 档位降级', '仅对自定义地址生效。中转回显 default 时按出站 Fast / Ultrafast 计费，显式 flex 降级仍然生效。', '仅在上游无论实际档位都返回 default 时开启。', '5h 触发', '7d 触发', '请至少选择一个自动用卡触发条件。']],
  ]) {
    const [name, description, hint, five, seven, required] = labels.map(v => JSON.stringify(v));
    patch(file, 'longContextBillingDesc:', `ignoreDefaultServiceTierDowngrade:${name},ignoreDefaultServiceTierDowngradeDesc:${description},ignoreDefaultServiceTierDowngradeCustomBaseUrlHint:${hint},longContextBillingDesc:`, billingReason);
    patch(file, 'threshold5h:', `condition5h:${five},condition7d:${seven},conditionRequired:${required},threshold5h:`, resetReason);
  }
}
