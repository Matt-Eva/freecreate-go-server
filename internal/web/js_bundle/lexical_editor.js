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
    const csrfToken = document.getElementsByName("gorilla.csrf.Token")[0].value;
    if (!csrfToken) {
      console.error("could not retrieve csrfToken!", csrfToken);
      return;
    }

    async function fetchJsonContent(chapterUuid, chapterContentDb) {
      try {
        const res = await fetch(
          `/web-api/json-chapter-content/${chapterUuid}/${chapterContentDb}`,
        );
        if (!res.ok) {
          const error = await res.text();
          throw new Error(error);
        } else if (res.redirected) {
          window.location.href = res.url;
        } else {
          const data = await res.json();
          console.log(data);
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
          const data = await res.text();
          console.log(data);
        }
      } catch (error) {
        console.error(error);
      }
    }

    const data = await fetchJsonContent(chapterUuid, chapterContentDb);

    let initialState;
    if (data.jsonContent !== null) {
      initialState = data.jsonContent;
    } else {
      initialState = "";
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
            updateChapterContent(chapterUuid, chapterContentDb, jsonState);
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
