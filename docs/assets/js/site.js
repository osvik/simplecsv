(function () {
  "use strict";

  var menuButton = document.querySelector(".menu-toggle");
  var navigation = document.querySelector(".site-nav");

  if (menuButton && navigation) {
    menuButton.addEventListener("click", function () {
      var isOpen = menuButton.getAttribute("aria-expanded") === "true";
      menuButton.setAttribute("aria-expanded", String(!isOpen));
      navigation.classList.toggle("is-open", !isOpen);
    });

    navigation.addEventListener("click", function (event) {
      if (event.target.matches("a")) {
        menuButton.setAttribute("aria-expanded", "false");
        navigation.classList.remove("is-open");
      }
    });
  }

  document.querySelectorAll(".highlight").forEach(function (block) {
    var code = block.querySelector("code");
    if (!code) {
      return;
    }

    var copyButton = document.createElement("button");
    copyButton.type = "button";
    copyButton.className = "copy-button";
    copyButton.textContent = "copy";
    copyButton.addEventListener("click", function () {
      var copy = navigator.clipboard && window.isSecureContext
        ? navigator.clipboard.writeText(code.textContent)
        : Promise.reject(new Error("Clipboard API unavailable"));

      copy.then(function () {
        copyButton.textContent = "copied";
        window.setTimeout(function () {
          copyButton.textContent = "copy";
        }, 1500);
      }).catch(function () {
        copyButton.textContent = "select code";
        window.setTimeout(function () {
          copyButton.textContent = "copy";
        }, 1500);
      });
    });
    block.appendChild(copyButton);
  });
})();
