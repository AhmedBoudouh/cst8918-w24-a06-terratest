package test

import (
	"context"
	"testing"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/compute/armcompute"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/network/armnetwork"
	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/assert"
)

func TestAzureLinuxVMCreation(t *testing.T) {
	subscriptionID := "1ea48bf6-84ae-4fec-8838-2df63d0bfcf9"
	labelPrefix := "boud0205"
	resourceGroupName := labelPrefix + "-A05-RG"
	vmName := labelPrefix + "A05VM"
	nicName := labelPrefix + "A05Nic"

	terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir: "../",
		Vars: map[string]interface{}{
			"labelPrefix": labelPrefix,
			"region":      "westus",
		},
	})

	defer terraform.Destroy(t, terraformOptions)
	terraform.InitAndApply(t, terraformOptions)

	// Authenticate using Azure CLI credentials via SDK
	cred, err := azidentity.NewAzureCLICredential(nil)
	assert.NoError(t, err, "Should be able to get Azure credentials")

	ctx := context.Background()

	// Test 1 - VM exists
	vmClient, err := armcompute.NewVirtualMachinesClient(subscriptionID, cred, nil)
	assert.NoError(t, err)
	vm, err := vmClient.Get(ctx, resourceGroupName, vmName, nil)
	assert.NoError(t, err, "VM should exist")
	assert.Equal(t, vmName, *vm.Name, "VM name should match")

	// Test 2 - NIC exists and is connected to VM
	nicClient, err := armnetwork.NewInterfacesClient(subscriptionID, cred, nil)
	assert.NoError(t, err)
	nic, err := nicClient.Get(ctx, resourceGroupName, nicName, nil)
	assert.NoError(t, err, "NIC should exist")
	assert.Equal(t, nicName, *nic.Name, "NIC name should match")
	assert.Equal(t, 1, len(vm.Properties.NetworkProfile.NetworkInterfaces), "VM should have exactly one NIC")

	// Test 3 - VM is running correct Ubuntu version
	assert.Equal(t, "0001-com-ubuntu-server-jammy", *vm.Properties.StorageProfile.ImageReference.Offer)
	assert.Equal(t, "22_04-lts-gen2", *vm.Properties.StorageProfile.ImageReference.SKU)
}
