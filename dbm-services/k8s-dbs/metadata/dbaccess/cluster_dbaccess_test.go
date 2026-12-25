package dbaccess

import (
	"errors"
	"k8s-dbs/metadata/model"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func newBatchQueryTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(mysql.New(mysql.Config{
		DSN: "test:test@tcp(localhost:3306)/test", SkipInitializeWithVersion: true,
	}), &gorm.Config{DryRun: true, DisableAutomaticPing: true})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })
	return db
}

func TestFindByDbmClusterIDsFullQuery(t *testing.T) {
	db := newBatchQueryTestDB(t)
	var query string
	require.NoError(t, db.Callback().Query().After("gorm:query").Register("test:full-clusters", func(tx *gorm.DB) {
		query = tx.Statement.SQL.String()
	}))
	dao := &K8sCrdClusterDbAccessImpl{db: db}
	clusters, err := dao.FindByDbmClusterIDs(nil)
	require.NoError(t, err)
	require.Empty(t, clusters)
	require.Empty(t, query)
	_, err = dao.FindByDbmClusterIDs([]uint64{101, 102})
	require.NoError(t, err)
	require.Contains(t, query, "SELECT * FROM `tb_k8s_crd_cluster`")
	require.Contains(t, query, "WHERE dbm_cluster_id IN (?,?)")
	require.Contains(t, query, "ORDER BY id")
}

func TestFindVMStorageClustersQuery(t *testing.T) {
	for _, byCrdID := range []bool{false, true} {
		db := newBatchQueryTestDB(t)
		var query string
		var args []interface{}
		require.NoError(t, db.Callback().Query().After("gorm:query").Register("test:vm-clusters", func(tx *gorm.DB) {
			query = tx.Statement.SQL.String()
			args = tx.Statement.Vars
			require.Empty(t, tx.Statement.Preloads)
		}))
		dao := &K8sCrdClusterDbAccessImpl{db: db}
		var ids, crdIDs []uint64
		if byCrdID {
			crdIDs = []uint64{222}
		} else {
			ids = []uint64{333}
		}
		_, err := dao.FindVMStorageClusters(ids, crdIDs)
		require.NoError(t, err)
		require.Contains(t, query, "c.bk_biz_id")
		require.Contains(t, query, "cfg.cluster_name AS k8s_cluster_name, r.chart_values")
		require.Contains(t, query, "r.k8s_cluster_config_id = c.k8s_cluster_config_id")
		require.Contains(t, query, "r.namespace = c.namespace AND r.release_name = c.cluster_name")
		require.NotContains(t, query, "tb_k8s_crd_storageaddon")
		require.NotContains(t, query, "a.addon_type")
		require.NotContains(t, query, "c.topo_name")
		if byCrdID {
			require.Contains(t, query, "c.id IN (?)")
			require.Contains(t, args, uint64(222))
		} else {
			require.Contains(t, query, "c.dbm_cluster_id IN (?)")
			require.Contains(t, args, uint64(333))
		}
	}
}

func TestBuildVMStorageServicesQuery(t *testing.T) {
	db := newBatchQueryTestDB(t)
	var query string
	var args []interface{}
	require.NoError(t, db.Callback().Query().After("gorm:query").Register("test:vm-services", func(tx *gorm.DB) {
		query = tx.Statement.SQL.String()
		args = tx.Statement.Vars
	}))
	services := make([]model.K8sClusterServiceModel, 0)
	require.NoError(t, buildVMStorageServicesQuery(db, []uint64{222, 333}).Find(&services).Error)
	require.Contains(t, query, "SELECT crd_cluster_id, service_name, external_addrs, annotations FROM `tb_k8s_cluster_service`")
	require.Contains(t, query, "WHERE crd_cluster_id IN (?,?) AND service_type = ? AND (service_name LIKE ? OR service_name LIKE ? OR service_name LIKE ?)")
	require.Equal(t, []interface{}{
		uint64(222), uint64(333), "LoadBalancer",
		vmInsertServiceNamePattern, vmSelectServiceNamePattern, vmStorageServiceNamePattern,
	}, args)
}

func TestAttachVMStorageServices(t *testing.T) {
	clusters := []model.VMStorageCluster{{ID: 101}, {ID: 102}}
	services := []model.K8sClusterServiceModel{
		{CrdClusterID: 102, ServiceName: "vm-vmselect-vmselect-clb"},
		{CrdClusterID: 101, ServiceName: "vm-vmstorage-clb-storage-0"},
	}
	attachVMStorageServices(clusters, services)
	require.Equal(t, []model.K8sClusterServiceModel{services[1]}, clusters[0].Services)
	require.Equal(t, []model.K8sClusterServiceModel{services[0]}, clusters[1].Services)
}

func TestFindVMStorageClustersSkipsServiceQueryWithoutClusters(t *testing.T) {
	db := newBatchQueryTestDB(t)
	calls := 0
	require.NoError(t, db.Callback().Query().After("gorm:query").Register("test:skip-vm-services", func(tx *gorm.DB) {
		calls++
		clusters, ok := tx.Statement.Dest.(*[]model.VMStorageCluster)
		if ok {
			*clusters = []model.VMStorageCluster{}
		}
	}))

	dao := &K8sCrdClusterDbAccessImpl{db: db}
	clusters, err := dao.FindVMStorageClusters([]uint64{333}, nil)
	require.NoError(t, err)
	require.Equal(t, 1, calls)
	require.Empty(t, clusters)
}

func TestFindVMStorageClustersLoadsFilteredServices(t *testing.T) {
	db := newBatchQueryTestDB(t)
	calls := 0
	require.NoError(t, db.Callback().Query().After("gorm:query").Register("test:load-vm-services", func(tx *gorm.DB) {
		calls++
		switch dest := tx.Statement.Dest.(type) {
		case *[]model.VMStorageCluster:
			*dest = []model.VMStorageCluster{{ID: 222}}
		case *[]model.K8sClusterServiceModel:
			*dest = []model.K8sClusterServiceModel{{CrdClusterID: 222, ServiceName: "vm-vmstorage-clb-storage-0"}}
		}
	}))

	dao := &K8sCrdClusterDbAccessImpl{db: db}
	clusters, err := dao.FindVMStorageClusters([]uint64{333}, nil)
	require.NoError(t, err)
	require.Equal(t, 2, calls)
	require.Equal(t, []model.K8sClusterServiceModel{{
		CrdClusterID: 222, ServiceName: "vm-vmstorage-clb-storage-0",
	}}, clusters[0].Services)
}

func TestFindRefsByDbmClusterIDsQuery(t *testing.T) {
	db := newBatchQueryTestDB(t)
	calls := 0
	var query string
	var args []interface{}
	require.NoError(t, db.Callback().Query().After("gorm:query").Register("test:capture-batch-clusters", func(tx *gorm.DB) {
		calls++
		query = tx.Statement.SQL.String()
		args = tx.Statement.Vars
	}))
	dao := &K8sCrdClusterDbAccessImpl{db: db}
	clusters, err := dao.FindRefsByDbmClusterIDs(nil)
	require.NoError(t, err)
	require.NotNil(t, clusters)
	require.Empty(t, clusters)
	require.Zero(t, calls)

	_, err = dao.FindRefsByDbmClusterIDs([]uint64{101, 102})
	require.NoError(t, err)
	require.Equal(t, 1, calls)
	require.Contains(t, query, "SELECT id, dbm_cluster_id, cluster_name, namespace, k8s_cluster_config_id FROM")
	require.Contains(t, query, "FROM `tb_k8s_crd_cluster`")
	require.Contains(t, query, "WHERE dbm_cluster_id IN (?,?)")
	require.Contains(t, query, "ORDER BY id")
	require.NotContains(t, query, "LIMIT")
	require.Equal(t, []interface{}{uint64(101), uint64(102)}, args)

	failure := errors.New("query failed")
	require.NoError(t, db.Callback().Query().Before("gorm:query").Register("test:fail-batch-clusters", func(tx *gorm.DB) {
		tx.AddError(failure)
	}))
	clusters, err = dao.FindRefsByDbmClusterIDs([]uint64{101})
	require.ErrorIs(t, err, failure)
	require.Nil(t, clusters)
}
