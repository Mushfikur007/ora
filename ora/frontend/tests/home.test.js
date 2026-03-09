import { render, screen } from "@testing-library/react";
import HomePage from "../pages/index";

// Mock next/router
jest.mock("next/router", () => ({
  useRouter: () => ({ pathname: "/", push: jest.fn(), replace: jest.fn(), query: {} }),
}));

// Mock next/link
jest.mock("next/link", () => {
  return ({ children, ...props }) => <a {...props}>{children}</a>;
});

// Mock framer-motion to avoid animation issues in tests
jest.mock("framer-motion", () => ({
  motion: {
    div: (props) => <div {...props} />,
    span: (props) => <span {...props} />,
  },
  AnimatePresence: ({ children }) => <>{children}</>,
}));

describe("HomePage", () => {
  it("renders dashboard heading", () => {
    render(<HomePage />);
    expect(screen.getByText(/welcome back/i)).toBeInTheDocument();
  });

  it("renders quick actions section", () => {
    render(<HomePage />);
    expect(screen.getByText(/quick actions/i)).toBeInTheDocument();
  });
});
