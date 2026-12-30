describe("Test organization", () => {
  beforeEach(() => {
    cy.openConsole();
  });

  it("test organization", () => {
    cy.visitListPage("/organizations");
    cy.openFirstRow();
    cy.visitPath("/organizations/built-in");
    cy.assertEditPageLoaded();
    // the org-scoped user list, a different route from /users
    cy.visitListPage("/organizations/built-in/users");
  });

  it("names the organization picked in the header in the sidebar", () => {
    const picked = {owner: "admin", name: "org-picked", displayName: "Picked Org"};
    cy.intercept("GET", "/api/get-organization-names*", {status: "ok", data: [picked]});
    cy.intercept("GET", "/api/get-organization?id=admin/org-picked", {status: "ok", data: picked});
    cy.visitPath("/");

    cy.get("header button[role=combobox]").click();
    cy.contains("[role=option]", "Picked Org").click();
    cy.get("[data-sidebar=header]").should("contain.text", "Picked Org");

    cy.get("header button[role=combobox]").click();
    cy.contains("[role=option]", "All").click();
    cy.get("[data-sidebar=header]").should("not.contain.text", "Picked Org");
  });
});
