document.addEventListener("DOMContentLoaded", () => {
  // get csrf token

  const csrfToken = document.getElementsByName("gorilla.csrf.Token")[0].value;
  console.log(csrfToken);
  if (!csrfToken) {
    console.error("could not retrieve csrfToken!", csrfToken);
    return;
  }

  // DOM elements

  const chapterUuid = document.getElementById("chapter_uuid").value;
  const writingUuid = document.getElementById("writing_uuid").value;
  const chapterContentDb = document.getElementById("chapter_content_db").value;

  const publishButton = document.getElementById("publish_button");
  const publishMessageBlock = document.getElementById("publish_message_block");

  const editChapterInfoForm = document.getElementById("edit_chapter_info_form");
  const editChapterTitleInput = document.getElementById("edit_chapter_title");
  const editChapterNumberInput = document.getElementById("edit_chapter_number");
  const submitEditChapterFormButton = document.getElementById(
    "submit_edit_chapter_form_button",
  );
  const editChapterInfoMessageBlock = document.getElementById(
    "edit_chapter_info_message_block",
  );
  const toggleEditChapterFormButton = document.getElementById(
    "edit_chapter_info_button",
  );

  // set initial state

  const chapterInfoState = {
    title: editChapterTitleInput.value,
    number: editChapterNumberInput.value,
  };

  // event listeners

  publishButton.addEventListener("click", publishChapter);

  editChapterInfoForm.addEventListener("submit", updateChapterInfo);

  toggleEditChapterFormButton.addEventListener("click", toggleChapterInfoForm);

  // publish / unpublish chatper

  async function publishChapter() {
    publishMessageBlock.textContent = "";

    const requestObject = {
      method: "PATCH",
      headers: {
        "Content-Type": "application/json",
        "X-CSRF-Token": csrfToken,
      },
    };

    try {
      const res = await fetch(
        `/web-api/chapter/${chapterUuid}/publish`,
        requestObject,
      );

      if (!res.ok) {
        const error = await res.text();
        throw new Error(error);
      } else if (res.redirected) {
        window.location.href = res.url;
      } else {
        const data = await res.json();
        if (data.published) {
          publishButton.textContent = "Unpublish";
        } else {
          publishButton.textContent = "Publish";
        }
      }
    } catch (error) {
      console.error(error);
      publishMessageBlock.textContent = error.message;
    }
  }

  // update chapter info

  async function updateChapterInfo(e) {
    e.preventDefault();
    editChapterInfoMessageBlock.textContent = "";

    const requestBody = {
      chapterTitle: editChapterTitleInput.value,
      chapterNumber: editChapterNumberInput.value,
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
      const res = await fetch(`/web-api/chapter/${chapterUuid}`, requestObject);

      if (!res.ok) {
        const error = await res.text();
        throw new Error(error);
      } else if (res.redirected) {
        window.location.href = res.url;
      } else {
        const data = await res.json();
        console.log(data);
        renderUpdatedChapterInfo(data);
      }
    } catch (error) {
      console.error(error);
      editChapterInfoMessageBlock.textContent = error.message;
    }
  }

  function renderUpdatedChapterInfo(data) {
    chapterInfoState.title = data.chapterTitle;
    chapterInfoState.number = data.chapterNumber;
    toggleChapterInfoForm();
  }

  // toggle chapter info form

  function toggleChapterInfoForm() {
    if (submitEditChapterFormButton.hidden) {
      submitEditChapterFormButton.hidden = false;
      toggleEditChapterFormButton.textContent = "cancel";
    } else {
      submitEditChapterFormButton.hidden = true;
      toggleEditChapterFormButton.textContent = "edit";
    }

    if (editChapterTitleInput.disabled) {
      editChapterTitleInput.disabled = false;
    } else {
      editChapterTitleInput.disabled = true;
      editChapterTitleInput.value = chapterInfoState.title;
    }

    if (editChapterNumberInput.disabled) {
      editChapterNumberInput.disabled = false;
    } else {
      editChapterNumberInput.disabled = true;
      editChapterNumberInput.value = chapterInfoState.number;
    }
  }
});
