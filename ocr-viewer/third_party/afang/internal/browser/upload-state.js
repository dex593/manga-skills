(function (route, key, decision) {
  if (location.pathname !== route) throw Error("Cuộc trò chuyện đã thay đổi.");
  const all = tiles();
  const visible = el => el.getClientRects().length && !el.closest('[hidden],[aria-hidden="true"]');
  const status = {
    count: all.length,
    busy: all.some(t => t.matches('[aria-busy=true]') || [...t.querySelectorAll('[role=progressbar],[aria-busy=true]')].some(visible))
  };
  const fold = s => s.normalize("NFD").replace(/\p{M}/gu, "").replace(/đ/gi, "d").replace(/\s+/g, " ").trim().toLowerCase();
  for (const dialog of document.querySelectorAll('dialog[open],[role=dialog],[role=alertdialog],mat-dialog-container,.cdk-overlay-pane')) {
    if (!visible(dialog) || dialog.closest('model-response,user-query,[data-message-author-role]')) continue;
    const lines = dialog.innerText.split(/\n+/).map(s => s.trim()).filter(Boolean);
    const title = lines.find(s => /^(?:tao noi dung tu hinh anh va tep|creat(?:e|ing)(?: content)? (?:with|from|using) images and files)$/i.test(fold(s)));
    if (!title) continue;
    const buttons = [...dialog.querySelectorAll('button,[role=button]')].filter(b => visible(b) && !b.disabled);
    const label = b => (b.innerText || b.ariaLabel || "").trim();
    const accept = buttons.find(b => /^(?:dong y|i agree|agree)$/.test(fold(label(b))));
    const cancel = buttons.find(b => /^(?:huy|cancel)$/.test(fold(label(b))));
    if (!accept || !cancel) continue;
    const body = lines.filter(s => s !== title && s !== label(accept) && s !== label(cancel)).join("\n");
    if (!body) continue;
    const content = JSON.stringify([title, body, label(accept), label(cancel)]);
    if (dialog.gwbNotice?.content !== content) dialog.gwbNotice = { content, id: crypto.randomUUID() };
    const id = dialog.gwbNotice.id;
    if (decision) {
      if (id !== key || !["accept", "cancel"].includes(decision)) throw Error("Thông báo của Gemini đã thay đổi.");
      (decision === "accept" ? accept : cancel).click();
      return status;
    }
    status.confirmation = {key:id, title, body, accept:label(accept), cancel:label(cancel)};
    return status;
  }
  if (decision) throw Error("Thông báo xác nhận đã đóng.");
  return status;
})
