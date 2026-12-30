import i18next from "i18next";
import {CheckboxTree, type TreeNode} from "@/components/common/CheckboxTree";
import {getAllNavGroups} from "@/lib/nav";

/** The console menu as a tree, so an organization can hide a whole section in one click. */
function getNavItemNodes(): TreeNode[] {
  return [
    {
      key: "all",
      title: i18next.t("general:All"),
      children: getAllNavGroups().map((group) => ({
        key: `${group.key}-top`,
        title: group.label,
        children: group.items.map((item) => ({key: item.key, title: item.label})),
      })),
    },
  ];
}

/**
 * The stored keys with the branches worked out again from their pages: the groups
 * have been rearranged since some organizations were saved, and "all" alone
 * stands for every page.
 */
function withBranches(checkedKeys: string[]): string[] {
  const all = checkedKeys.includes("all");
  const checked = new Set(checkedKeys);
  getAllNavGroups().forEach((group) => {
    if (all) {
      group.items.forEach((item) => checked.add(item.key));
    }
    if (group.items.every((item) => checked.has(item.key))) {
      checked.add(`${group.key}-top`);
    }
  });
  return [...checked];
}

/** the header buttons an organization can hide, port of web/src/common/WidgetItemTree.js */
function getWidgetItemNodes(): TreeNode[] {
  return [
    {
      key: "all",
      title: i18next.t("general:All"),
      children: [
        {key: "tour", title: i18next.t("general:Tour")},
        {key: "theme", title: i18next.t("theme:Theme")},
      ],
    },
  ];
}

interface ItemTreeProps {
  checkedKeys: string[];
  onCheck: (checkedKeys: string[]) => void;
  disabled?: boolean;
}

export function NavItemTree({checkedKeys, onCheck, disabled}: ItemTreeProps) {
  return (
    <CheckboxTree
      nodes={getNavItemNodes()}
      checkedKeys={withBranches(checkedKeys)}
      onCheck={onCheck}
      disabled={disabled}
      defaultExpandedKeys={["all"]}
      className="max-h-96 overflow-auto"
    />
  );
}

export function WidgetItemTree({checkedKeys, onCheck, disabled}: ItemTreeProps) {
  return (
    <CheckboxTree
      nodes={getWidgetItemNodes()}
      checkedKeys={checkedKeys}
      onCheck={onCheck}
      disabled={disabled}
      defaultExpandedKeys={["all"]}
    />
  );
}
