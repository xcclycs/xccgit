package main

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"
)

func main() {
	// Test 1: map[string]any{}
	tmpl1 := template.Must(template.New("test1").Parse(`<script>
var x = {{.}};
</script>`))
	var buf1 bytes.Buffer
	tmpl1.Execute(&buf1, map[string]any{})
	fmt.Println("Test 1 (map[string]any{}):")
	fmt.Println(buf1.String())

	// Test 2: template.HTML string
	tmpl2 := template.Must(template.New("test2").Parse(`<script>
var x = {{.}};
</script>`))
	var buf2 bytes.Buffer
	tmpl2.Execute(&buf2, template.HTML("发生了一个错误"))
	fmt.Println("Test 2 (HTML with Chinese):")
	fmt.Println(buf2.String())

	// Test 3: Complex i18n object
	tmpl3 := template.Must(template.New("test3").Parse(`<script>
window.config = {
    i18n: {
        error_occurred: {{.}},
    },
};
</script>`))
	var buf3 bytes.Buffer
	tmpl3.Execute(&buf3, template.HTML("发生了一个错误"))
	fmt.Println("Test 3 (i18n object):")
	fmt.Println(buf3.String())

	// Test 4: Remove label with special chars
	tmpl4 := template.Must(template.New("test4").Parse(`<script>
var x = {{.}};
</script>`))
	var buf4 bytes.Buffer
	tmpl4.Execute(&buf4, template.HTML("删除标签「%s」"))
	fmt.Println("Test 4 (remove_label_str):")
	fmt.Println(buf4.String())

	// Test 5: Full config object
	tmpl5 := template.Must(template.New("test5").Parse(`<script>
window.config = {
    appUrl: 'http://localhost:3000/',
    appSubUrl: '',
    assetUrlPrefix: '',
    runModeIsProd: true,
    customEmojis: {{.CustomEmojis}},
    pageData: {{.PageData}},
    notificationSettings: {{.NotificationSettings}},
    enableTimeTracking: false,
    mermaidMaxSourceCharacters: 5000,
    sharedWorkerUri: '/assets/js/eventsource.sharedworker.js',
    i18n: {
        error_occurred: {{.ErrorOccurred}},
        remove_label_str: {{.RemoveLabelStr}},
        modal_confirm: {{.ModalConfirm}},
        modal_cancel: {{.ModalCancel}},
        more_items: {{.MoreItems}},
        copy_success: {{.CopySuccess}},
        copy_error: {{.CopyError}},
    },
};
</script>`))
	var buf5 bytes.Buffer
	tmpl5.Execute(&buf5, map[string]any{
		"CustomEmojis":         map[string]string{"git": ":git:", "gitea": ":gitea:", "codeberg": ":codeberg:", "gitlab": ":gitlab:", "github": ":github:", "gogs": ":gogs:"},
		"PageData":             map[string]any{},
		"NotificationSettings": map[string]any{},
		"ErrorOccurred":        template.HTML("发生了一个错误"),
		"RemoveLabelStr":       template.HTML("删除标签「%s」"),
		"ModalConfirm":         template.HTML("确认"),
		"ModalCancel":          template.HTML("取消"),
		"MoreItems":            template.HTML("更多选项"),
		"CopySuccess":          template.HTML("复制成功！"),
		"CopyError":            template.HTML("复制失败"),
	})
	fmt.Println("Test 5 (full config):")
	fmt.Println(buf5.String())

	// Check if there are any syntax errors
	js := buf5.String()
	js = strings.TrimPrefix(js, "<script>\n")
	js = strings.TrimSuffix(js, "\n</script>")
	
	// Check for common issues
	if strings.Contains(js, "map[") {
		fmt.Println("ERROR: Found 'map[' in output - invalid JavaScript!")
	}
	if strings.Contains(js, "<no value>") {
		fmt.Println("ERROR: Found '<no value>' in output - invalid JavaScript!")
	}
	fmt.Println("JS length:", len(js))
}