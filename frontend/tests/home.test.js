import { render, screen } from "@testing-library/react";
import HomePage from "../pages/index";

describe("HomePage", () => {
  it("renders ORA ERP heading", () => {
    render(<HomePage />);
    expect(screen.getByText("ORA ERP")).toBeInTheDocument();
  });
});
