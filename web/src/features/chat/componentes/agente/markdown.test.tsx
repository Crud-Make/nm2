import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";

import { Markdown } from "./markdown";

test("renderiza negrito, lista e link sem HTML cru", () => {
  const { container } = render(
    <Markdown
      texto={
        "# Título\n**Privacidade:** ok\n- um\n- dois\n1. a\n[site](https://x.com) <b>x</b>"
      }
    />,
  );
  expect(screen.getByText("Privacidade:").tagName).toBe("STRONG");
  expect(container.querySelectorAll("ul li")).toHaveLength(2);
  expect(container.querySelectorAll("ol li")).toHaveLength(1);
  expect(screen.getByRole("link", { name: "site" }).getAttribute("href")).toBe(
    "https://x.com",
  );
  expect(container.querySelector("b")).toBeNull();
});
