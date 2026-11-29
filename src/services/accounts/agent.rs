use super::account::{AccountId, Role};
use super::service::ProvisionAgentError;
use super::store::StoredRole;

pub enum AgentProvisioning {
    Create,
    ResetPassword(AccountId),
}

pub fn provisioning_for(
    existing: Option<&StoredRole>,
) -> Result<AgentProvisioning, ProvisionAgentError> {
    let Some(stored) = existing else {
        return Ok(AgentProvisioning::Create);
    };
    match stored.role {
        Role::Agent => Ok(AgentProvisioning::ResetPassword(stored.account_id)),
        Role::Customer => Err(ProvisionAgentError::BelongsToCustomer),
    }
}
