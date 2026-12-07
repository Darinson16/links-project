import { linkService } from "./https/service/linkService";
import "./style.css";

const linksResponse = await linkService.getAll();

const links = linksResponse.data ?? [];

document.querySelector("#app").insertAdjacentHTML(
  "beforeend",
  links
    .map(({ id, name, linkUrl, categoryId }) => {
      return `<a href="${linkUrl}" target="_blank" rel="noopener noreferrer">${name}</a>`;
    })
    .join(""),
);
