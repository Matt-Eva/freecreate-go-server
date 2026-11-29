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

export default function initLexical() {
  const lexicalRoot = document.getElementById("lexical-editor");
  const editorSaveButton = document.getElementById("editor_save_button");
  console.log(editorSaveButton);
  const writingUuid = document.getElementById("writing_uuid").value;
  console.log(writingUuid);
  const chapterUuid = document.getElementById("chapter_uuid").value;
  console.log(chapterUuid);

  let timeoutId;

  if (lexicalRoot) {
    console.log("running lexical");
    runLexical();
  } else {
    console.log("lexical editor not present");
  }

  function runLexical() {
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
        editorSaveButton.addEventListener("click", () => {
          editor.read("force-commit", () => {
            const jsonState = editor.getEditorState().toJSON();
            console.log(jsonState);
          });
        });

        const stateRef = document.querySelector("#lexical-state");
        return editor.registerUpdateListener(({ editorState }) => {
          if (timeoutId) {
            clearTimeout(timeoutId);
          }

          timeoutId = setTimeout(() => {
            console.log(editorState.toJSON());
          }, 3000);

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
}
