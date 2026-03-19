import React from 'react';

interface CollaboratorListProps {
  collaborators: Array<{
    id: string;
    username: string;
    email: string;
    avatar_url?: string;
  }>;
}

const CollaboratorList: React.FC<CollaboratorListProps> = ({ collaborators }) => {
  return (
    <div className="cw-collab-card">
      <div className="cw-section-title">Collaborators</div>
      <div className="cw-collab-list">
        {collaborators.length === 0 && <div className="cw-muted">No collaborators online.</div>}
        {collaborators.map((user) => (
          <div key={user.id} className="cw-collab-item">
            <div className="cw-avatar">{user.username.charAt(0).toUpperCase()}</div>
            <div className="cw-collab-meta">
              <div className="cw-collab-name">{user.username}</div>
              <div className="cw-collab-email">{user.email}</div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default CollaboratorList;
