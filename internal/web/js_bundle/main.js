import initLexical from "./lexical_editor";

console.log("running bundle js");

async function testEndpoint() {
  const csrfToken = document.getElementsByName("gorilla.csrf.Token")[0].value;
  if (!csrfToken) {
    console.error("could not retrieve csrfToken!", csrfToken);
    return;
  }

  try {
    console.log("testing-endpoint");
    const res = await fetch("/web-api/test-bundle-endpoint", {
      method: "PATCH",
      headers: {
        "Content-Type": "application/json",
        "X-CSRF-Token": csrfToken,
      },
      body: JSON.stringify({ hello: "world" }),
    });
    if (!res.ok) {
      const error = await res.text();
      throw new Error(error);
    } else {
      console.log("no issues");
    }
  } catch (error) {
    console.error(error);
  }
}

testEndpoint();

initLexical();
