import { ClipboardDOMImportExtension } from "@lexical/clipboard";
import { HistoryExtension } from "@lexical/history";
import { RichTextExtension } from "@lexical/rich-text";
import { buildEditorFromExtensions } from "@lexical/extension";
import {
  $createParagraphNode,
  $createTextNode,
  $getRoot,
  configExtension,
  defineExtension,
} from "lexical";

console.log("running js bundle");

export const AppExtension = defineExtension({
  $initialEditorState() {
    $getRoot().append(
      $createParagraphNode().append($createTextNode("Hello world")),
    );
  },
  dependencies: [
    RichTextExtension,
    ClipboardDOMImportExtension,
    configExtension(HistoryExtension, { delay: 300 }),
  ],
  name: "@lexical/examples/vanilla-js",
  namespace: "Vanilla JS Demo",
  register(editor) {
    const stateRef = document.querySelector("#lexical-state");
    return editor.registerUpdateListener(({ editorState }) => {
      stateRef.value = JSON.stringify(
        editorState.read(() => editorState.toJSON(true), { editor }),
        null,
        2,
      );
    });
  },
  theme: {
    paragraph: "editor-paragraph",
    text: { bold: "editor-text-bold", italic: "editor-text-italic" },
  },
});

const editor = buildEditorFromExtensions(AppExtension);
editor.setRootElement(document.getElementById("lexical-editor"));

// Accept Vite updates; HMRExtension preserves editor state.
// In an application, also call dispose() when removing the editor permanently.
