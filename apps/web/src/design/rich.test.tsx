// @vitest-environment happy-dom
import { render, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { Rich } from "./rich";

it("renders formatting and only allowed mentions as text nodes", () => {
  const { container } = render(
    <Rich
      mentions={new Set(["Maria"])}
      text={"Olá **time**, `código` @Maria @Joao <img src=x>"}
    />,
  );
  expect(screen.getByText("time").tagName).toBe("B");
  expect(screen.getByText("código").tagName).toBe("CODE");
  expect(screen.getByText("@Maria").classList.contains("men")).toBe(true);
  expect(container.textContent).toContain("@Joao <img src=x>");
  expect(container.querySelector("img")).toBeNull();
});

it("highlights mentions when no allowlist is supplied", () => {
  render(<Rich text="@Ana" />);
  expect(screen.getByText("@Ana").classList.contains("men")).toBe(true);
});
