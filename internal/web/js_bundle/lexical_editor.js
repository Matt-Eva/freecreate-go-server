import { ClipboardDOMImportExtension } from "@lexical/clipboard";
import { HistoryExtension } from "@lexical/history";
import { RichTextExtension } from "@lexical/rich-text";
import { buildEditorFromExtensions } from "@lexical/extension";
import { $generateHtmlFromNodes } from "@lexical/html";
import {
  $createParagraphNode,
  $createTextNode,
  $getRoot,
  $getSelection,
  configExtension,
  defineExtension,
  SELECTION_CHANGE_COMMAND,
} from "lexical";

export default function initLexical() {
  const lexicalRoot = document.getElementById("lexical-editor");

  let timeoutId;

  if (lexicalRoot) {
    console.log("running lexical");

    runLexical();
  } else {
    console.log("lexical editor not present");
  }

  async function runLexical() {
    const editorSaveButton = document.getElementById("editor_save_button");
    const chapterUuid = document.getElementById("chapter_uuid").value;
    const chapterContentDb =
      document.getElementById("chapter_content_db").value;
    const savingMessage = document.getElementById("saving_message");
    console.log("line 33", savingMessage);
    const csrfToken = document.getElementsByName("gorilla.csrf.Token")[0].value;
    if (!csrfToken) {
      console.error("could not retrieve csrfToken!", csrfToken);
      return;
    }

    async function fetchJsonContent(chapterUuid, chapterContentDb) {
      try {
        const res = await fetch(
          `/web-api/my-json-chapter-content/${chapterUuid}/${chapterContentDb}`,
        );
        if (!res.ok) {
          const error = await res.text();
          throw new Error(error);
        } else if (res.redirected) {
          window.location.href = res.url;
        } else {
          const data = await res.json();
          console.log("line 50", data);
          return data;
        }
      } catch (error) {
        console.error(error);
      }
    }

    async function updateChapterContent(
      chapterUuid,
      chapterContentDb,
      jsonContent,
    ) {
      const requestBody = {
        jsonContent,
      };

      const requestObject = {
        method: "PATCH",
        headers: {
          "Content-Type": "application/json",
          "X-CSRF-Token": csrfToken,
        },
        body: JSON.stringify(requestBody),
      };

      try {
        savingMessage.textContent = "Saving...";

        const res = await fetch(
          `/web-api/chapter-content/${chapterUuid}/${chapterContentDb}`,
          requestObject,
        );
        if (!res.ok) {
          const error = await res.text();
          throw new Error(error);
        } else if (res.redirected) {
          window.location.href = res.url;
        } else {
          savingMessage.textContent = "Saved.";
          const data = await res.text();
          console.log(data);
        }
      } catch (error) {
        console.error(error);
      }
    }

    const data = await fetchJsonContent(chapterUuid, chapterContentDb);
    let initialState = data.jsonContent;

    if (!initialState.root) {
      initialState = null;
    }

    const AppExtension = defineExtension({
      $initialEditorState: initialState,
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
            // updateChapterContent(chapterUuid, chapterContentDb, jsonState);
          });
        });

        return editor.registerUpdateListener(({ editorState }) => {
          if (timeoutId) {
            clearTimeout(timeoutId);
          }

          editor.update(() => {
            const selection = $getSelection();
            console.log(selection);
          });

          timeoutId = setTimeout(() => {
            console.log(editorState.toJSON());
          }, 3000);
        });
      },
      theme: {
        paragraph: "editor-paragraph",
        text: { bold: "editor-text-bold", italic: "editor-text-italic" },
      },
    });

    const editor = buildEditorFromExtensions(AppExtension);
    editor.setRootElement(lexicalRoot);

    // editor.registerCommand(SELECTION_CHANGE_COMMAND, () => {
    //   const selection = $getSelection();
    //   console.log(selection);
    // });
  }
}
