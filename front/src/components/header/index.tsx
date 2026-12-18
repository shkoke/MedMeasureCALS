import type { RefineThemedLayoutHeaderProps } from '@refinedev/antd';
import { Layout as AntdLayout, Space, Switch, Typography, theme } from 'antd';
import React, { useContext } from 'react';
import { ColorModeContext } from '../../contexts/color-mode';

const { useToken } = theme;
const { Text } = Typography;

export const Header: React.FC<RefineThemedLayoutHeaderProps> = ({ sticky = true }) => {
  const { token } = useToken();
  const { mode, setMode } = useContext(ColorModeContext);

  const headerStyles: React.CSSProperties = {
    backgroundColor: token.colorBgElevated,
    display: 'flex',
    justifyContent: 'space-between',
    alignItems: 'center',
    padding: '0 24px',
    height: '64px',
    borderBottom: `1px solid ${token.colorBorderSecondary}`,
  };

  if (sticky) {
    headerStyles.position = 'sticky';
    headerStyles.top = 0;
    headerStyles.zIndex = 10;
  }

  return (
    <AntdLayout.Header style={headerStyles}>
      <Text strong style={{ fontSize: 15 }}>
        МедМетрология CALS — Учёт медицинской измерительной техники
      </Text>
      <Space>
        <Switch
          checkedChildren="🌙"
          unCheckedChildren="☀️"
          onChange={() => setMode(mode === 'light' ? 'dark' : 'light')}
          checked={mode === 'dark'}
        />
      </Space>
    </AntdLayout.Header>
  );
};
