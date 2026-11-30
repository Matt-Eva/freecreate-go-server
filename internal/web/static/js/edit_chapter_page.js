document.addEventListener("DOMContentLoaded", () => {
  const csrfToken = document.getElementsByName("gorilla.csrf.Token")[0].value;
  console.log(csrfToken);
  if (!csrfToken) {
    console.error("could not retrieve csrfToken!", csrfToken);
    return;
  }

  const testButton = document.getElementById("test");

  testButton.addEventListener("click", testEndpoint);

  async function testEndpoint() {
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
});
