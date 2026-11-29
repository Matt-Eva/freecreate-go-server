import { ClipboardDOMImportExtension } from "@lexical/clipboard";
import { HistoryExtension } from "@lexical/history";
import { RichTextExtension } from "@lexical/rich-text";
import { buildEditorFromExtensions } from "@lexical/extension";
import { $generateHtmlFromNodes } from "@lexical/html";
import {
  $createParagraphNode,
  $createTextNode,
  $getRoot,
  configExtension,
  defineExtension,
} from "lexical";

console.log("running js bundle");

const lexicalRoot = document.getElementById("lexical-editor");

if (lexicalRoot) {
  initLexical();
} else {
  console.log("lexical editor not present");
}

function initLexical() {
  const AppExtension = defineExtension({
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
        console.log(editorState.toJSON(true));
        const htmlString = editor.read(() =>
          $generateHtmlFromNodes(editor, null),
        );
        console.log(htmlString);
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
  editor.setRootElement(lexicalRoot);
}

// Accept Vite updates; HMRExtension preserves editor state.
// In an application, also call dispose() when removing the editor permanently.
