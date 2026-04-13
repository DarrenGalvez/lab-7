import emitter from "./modules/event-emitter.js";
import { registerEvent } from "./modules/data-service.js";

const form = document.getElementById("eventForm");
const errorMsg = document.getElementById("errorMsg");

form.addEventListener("submit", (e) => {
  e.preventDefault();

  const date = document.getElementById("eventDate").value;
  const tickets = Number(document.getElementById("tickets").value);
  const terms = document.getElementById("terms").checked;

  const today = new Date().toISOString().split("T")[0];

  if (!date || date <= today) {
    emitter.emit("validationError", "Event date must be in the future.");
    return;
  }

  if (tickets < 1 || tickets > 5) {
    emitter.emit("validationError", "Tickets must be between 1 and 5.");
    return;
  }

  if (!terms) {
    emitter.emit("validationError", "You must accept the terms.");
    return;
  }

  emitter.emit("validSubmission", { date, tickets, terms });
});

emitter.on("validationError", (message) => {
  errorMsg.textContent = message;
});

emitter.on("validSubmission", async (data) => {
  errorMsg.textContent = "";

  try {
    const result = await registerEvent(data);
    alert(result.message);
    form.reset();
  } catch (error) {
    errorMsg.textContent = error.message || "Server error.";
  }
});
