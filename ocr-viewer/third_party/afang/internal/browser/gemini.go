package browser

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"geminibridge/internal/notice"

	"github.com/chromedp/cdproto/dom"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/cdproto/runtime"
	c "github.com/chromedp/chromedp"
)

func js(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		// Never let a missing argument shift the target of a click or upload.
		return "(()=>{throw Error('Invalid browser argument')})()"
	}
	return string(b)
}

func onPage[T any](ctx context.Context, origin, body string) (T, error) {
	return c.Run(ctx, c.Evaluate[T]("(()=>{if(location.origin!=="+js(origin)+")throw Error('Return to Gemini');"+body+"})()"))
}

// Only inspect draft attachment tiles. Progress indicators elsewhere in Gemini can run indefinitely.
const attachmentState = `const tiles=()=>{const rich=[...document.querySelectorAll("[data-composer-attachments] .composer-attachment-surface[role=button],ms-prompt-box .prompt-media-item-container,ms-prompt-input-wrapper ms-file-chunk,ms-prompt-box ms-file-chunk,ms-prompt-input-wrapper ms-image-chunk,ms-prompt-box ms-image-chunk,ms-prompt-input-wrapper ms-file-thumbnail,ms-prompt-box ms-file-thumbnail,.file-preview-container,gem-attachment,file-preview,[data-test-id='file-preview'],.attachment-preview")].filter(e=>e.getClientRects().length && !e.closest("ms-chat-turn,user-query,model-response,[data-message-author-role],[data-chatgpt-search-unit-key],[data-response-body]"));if(rich.length)return rich.filter(e=>!rich.some(parent=>parent!==e && parent.contains(e)));return [...document.querySelectorAll('button[aria-label]')].filter(e=>e.getClientRects().length && /^(remove (attachment|file|image)|loại bỏ |đóng tệp đính kèm|(?:xóa|xoá) (tệp|ảnh))/i.test(e.ariaLabel) && !e.closest("ms-chat-turn,user-query,model-response"))};`

//go:embed upload-state.js
var uploadStateScript string

type UploadChoice struct{ Source, Key, Decision string }
type uploadNotice struct {
	Key    string `json:"key"`
	Title  string `json:"title"`
	Body   string `json:"body"`
	Accept string `json:"accept"`
	Cancel string `json:"cancel"`
}
type UploadResult struct {
	Confirmation *uploadNotice `json:"confirmation,omitempty"`
	Canceled     bool          `json:"canceled,omitempty"`
	Accepted     bool          `json:"accepted,omitempty"`
}
type uploadWait struct {
	route, source, key string
}
type uploadStatus struct {
	Count        int
	Busy         bool
	Confirmation *uploadNotice
}

func (t *Tab) Upload(ctx context.Context, path, chat string, choice UploadChoice) (UploadResult, error) {
	t.serial.Lock()
	defer t.serial.Unlock()
	if t.apiMode {
		return t.apiUpload(ctx, path, chat)
	}
	var result UploadResult
	if !t.Allowed() || !chatPath.MatchString(chat) || chat != t.Conversation() {
		return result, notice.Message("Cuộc trò chuyện đã thay đổi.")
	}
	read := func(key, decision string) (uploadStatus, error) {
		return onPage[uploadStatus](ctx, t.origin, attachmentState+"return "+uploadStateScript+"("+js(chat)+","+js(key)+","+js(decision)+")")
	}
	state, err := read("", "")
	if err != nil {
		return result, err
	}
	before := state.Count
	if choice.Decision != "" {
		w := t.uploadWait
		if w == nil || w.key == "" || w.key != choice.Key || w.route != chat || w.source != choice.Source {
			return result, notice.Message("Yêu cầu xác nhận đã thay đổi.")
		}
		if _, err = read(choice.Key, choice.Decision); err != nil {
			return result, err
		}
		t.uploadWait = nil
		if choice.Decision == "cancel" {
			result.Canceled = true
			return result, nil
		}
	} else if state.Confirmation == nil {
		if err = pasteFile(ctx, t.origin, path, chat); err != nil {
			return result, err
		}
	}
	tick := time.NewTicker(150 * time.Millisecond)
	defer tick.Stop()
	for {
		state, err = read("", "")
		if err != nil {
			return result, err
		}
		if confirmation := state.Confirmation; confirmation != nil && confirmation.Key != choice.Key {
			if old := t.uploadWait; old != nil && old.route == chat && old.key == confirmation.Key && old.source != choice.Source {
				return result, notice.Message("Hãy hoàn tất xác nhận cho ảnh trước.")
			}
			t.uploadWait = &uploadWait{route: chat, source: choice.Source, key: confirmation.Key}
			result.Confirmation = confirmation
			return result, nil
		}
		if state.Confirmation == nil && (choice.Decision == "accept" || state.Count > before && !state.Busy) {
			result.Accepted = choice.Decision == "accept"
			return result, nil
		}
		select {
		case <-ctx.Done():
			return result, notice.Message("Gemini chưa xác nhận ảnh vừa dán. Kiểm tra tệp đính kèm trước khi gửi lại.")
		case <-tick.C:
		}
	}
}

func pasteFile(ctx context.Context, origin, path, route string) error {
	if err := focusPrompt(ctx, origin); err != nil {
		return err
	}
	// Give Chrome a File without opening a picker or touching the Windows clipboard.
	node, err := onPage[*runtime.RemoteObject](ctx, origin, "const f=document.createElement('input');f.type='file';return f")
	if err != nil {
		return err
	}
	defer func() {
		cleanup, end := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer end()
		if _, err := c.Call(cleanup, runtime.ReleaseObject, runtime.ReleaseObjectParams{ObjectID: node.ObjectID}); err != nil && ctx.Err() == nil {
			slog.Debug("Could not release the temporary Chrome file input")
		}
	}()
	if _, err = c.Call(ctx, dom.SetFileInputFiles, dom.SetFileInputFilesParams{ObjectID: node.ObjectID, Files: []string{path}}); err != nil {
		return err
	}
	// A confirmation can outlive the HTTP request and its temporary file.
	paste := `async function(){const file=this.files[0];if(!file)return false;const blob=new File([await file.arrayBuffer()],file.name,{type:file.type});if(location.origin!==` + js(origin) + `||location.pathname!==` + js(route) + `)return false;const editor=document.activeElement;if(!editor?.matches('[contenteditable=true],textarea'))return false;const d=new DataTransfer();d.items.add(blob);editor.dispatchEvent(new ClipboardEvent('paste',{clipboardData:d,bubbles:true,cancelable:true,composed:true}));return true}`
	result, err := c.Call(ctx, runtime.CallFunctionOn, runtime.CallFunctionOnParams{FunctionDeclaration: paste, ObjectID: node.ObjectID, ReturnByValue: new(true), UserGesture: new(true), AwaitPromise: new(true)})
	if err != nil {
		return err
	}
	if result.ExceptionDetails != nil || result.Result == nil || string(result.Result.Value) != "true" {
		return notice.Message("Ô soạn Gemini đã thay đổi. Hãy kiểm tra cuộc trò chuyện.")
	}
	return nil
}
func pick(ctx context.Context, origin string, x, y float64) error {
	ok, err := onPage[bool](ctx, origin, "let el=document.elementFromPoint("+js(x)+","+js(y)+");"+`
 while(el?.shadowRoot){const inner=el.shadowRoot.elementFromPoint(`+js(x)+","+js(y)+`);if(!inner||inner===el)break;el=inner}
 if(!el)return false;
 const output=el.closest('generated-image,model-response,[data-message-author-role="assistant"],[data-test-id*="generated-image"]');
 if(!output || !output.querySelector('img'))return false;
 const image=el.closest('generated-image')||el.closest('figure')||output;
 if(image.querySelectorAll('img').length!==1)return false;
 const buttons=[...image.querySelectorAll('button,[role=button]')].filter(b=>/download|tải[^\n]*xuống/i.test(b.ariaLabel||b.title||b.textContent));
 if(buttons.length!==1)return false;buttons[0].click();return true`)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("use the original Download button on the desired Gemini image")
	}
	return nil
}
func focusPrompt(ctx context.Context, origin string) error {
	ok, err := onPage[bool](ctx, origin, studio("focusEditor", "", "", ""))
	if err != nil {
		return err
	}
	if !ok {
		return notice.Message("Ô chat Gemini chưa sẵn sàng. Hoàn tất đăng nhập hoặc tải lại Gemini.")
	}
	return nil
}
func preset(ctx context.Context, origin, text string) error {
	if err := focusPrompt(ctx, origin); err != nil {
		return err
	}
	_, err := c.Call(ctx, input.InsertText, input.InsertTextParams{Text: text})
	return err
}
