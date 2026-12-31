<?php


class DB {

	private static $_instance = null;

	private $_pdo,
			$_error = false,
			$_query,
			$_results,
			$_lastInsertId,
			$_isDOne = false,
			$_count = 0;



	public function __construct()
	{
		try {
			$this->_pdo = new PDO('mysql:host=' . HOST . ';dbname=' . DBNAME , USERNAME, PASSWORD);
		} catch(PDOException $e) {
			die($e->getMessage());
		}
	} // END construct


	public static function getInstance()
	{
		if(empty(self::$_instance)) 
		{
			self::$_instance = new DB;
		}
		return self::$_instance;
	} // END getInstance



	public function query($sql, $params = [])
	{	
		$this->_error = false;
		if($this->_query = $this->_pdo->prepare($sql)) 
		{
			$x = 1;

			foreach ($params as $param) 
			{
				$this->_query->bindvalue($x, $param);
				$x++;
			}
			
			if($this->_query->execute())
			{
				$this->_results 		= $this->_query->fetchAll(PDO::FETCH_OBJ);
				$this->_count 			= $this->_query->rowCount();
				$this->_lastInsertId 	= $this->_pdo->lastInsertId();
				$this->_isDOne			= true;
			} else
			{
				print_r($this->_query->errorInfo());
				$this->_error = true;
				die();
				
			}


		}
		return $this;
	} // END query



	private function action($action, $table, $where = []) 
	{
		if(count($where) === 3)
		{
			$operators = ['=', '<', '>', '<=', '>='];

			$field 		= $where[0];
			$operator 	= $where[1];
			$value 		= $where[2];

			if(in_array($operator, $operators))
			{
				$sql = "{$action} FROM {$table} WHERE {$field} {$operator} ? ";
				if(!$this->query($sql,[$value])->error())
				{
					return $this;
				}
			}
		}
		return false;
	} // END action

 

	public function insert($table, $data = [])
	{
		$fields = array_keys($data);
		$values = '';
		$x = 1;
		foreach ($fields as $field) 
		{		
			$values .= '?';

			if($x < count($fields))
			{
				$values .= ', ';
			}
			$x++;
		}

		$sql = "INSERT INTO {$table} (`". implode('`, `', $fields)  ."`) VALUES({$values})";
		//die($sql);
		if(!$this->query($sql, $data)->error())
		{
			return true;
		}
		return false;
	} // END insert



	public function insertMultiRows($table, $fields, $data) {

		$fields = implode('`, `', $fields);

		$sql = "INSERT INTO {$table} (`{$fields}`) VALUES " .  implode(',', $data);
		//die($sql);
		if(!$this->query($sql, [])->error())
		{
			return true;
		}
		return false;


	} // END insertMultiRows




	public function update($table, $id, $data = [])
	{
		$set = '';
		$x = 1;

		foreach ($data as $field => $value) {
			
			$set .= "`{$field}` = ? ";

			if($x < count($data))
			{	
				$set .= ', ';
			}
			$x++;
		}

		$sql = "UPDATE `{$table}` SET {$set} WHERE `id` = {$id}";

		//die($sql);
		
		if(!$this->query($sql, $data)->error())
		{
			return true;
		}
		return false;

	} // END update


	public function multiUpdate($table, $set, $where, $field) {

		$values = '';
		$x = 1;
		foreach ($where as $data) 
		{		
			$values .= '?';

			if($x < count($where))
			{
				$values .= ', ';
			}
			$x++;
		}

		$sql = "UPDATE {$table} SET {$set} WHERE {$field} IN ({$values})";


		//die($sql);

		if(!$this->query($sql, $where)->error())
		{
			return true;
		}
		return false;

	}



	public function get($table, $where)
	{
		$action = "SELECT * ";
		$this->action($action, $table, $where);
		return $this;
	} // END get



	public function delete($table, $where) 
	{
		return $this->action("DELETE ", $table, $where);
	} // END Delete function



	public function getLastRecord($table, $field)
	{
		$sql = "SHOW TABLE STATUS LIKE '{$table}';";
		return $this->query($sql, [])->first()->Auto_increment;
		//$sql = "SELECT {$field} FROM {$table} WHERE ? ORDER BY {$field} DESC LIMIT 1";
		//return (!empty($this->query($sql, ['1'])->results())) ? $this->first()->$field : 1;

	}



	public function getBackup($table = 'cards') {

		$backup_file  = "c:\\wamp\\www\\chargeprint\\backup/" . "{$table}" . ".sql";
		$sql = "SELECT * INTO OUTFILE '$backup_file' FROM $table";

		//die($sql);
		$this->query($sql, ['']);

	}



	public function results()
	{
		return $this->_results;
	} // END results


	public function first()
	{
		return $this->results()[0] ?? null;
	} // END first



	public function count() 
	{
		return $this->_count;
	} // END count




	public function error() 
	{
		return $this->_error;
	} // END error


	public function getErrorInfo()
	{
		return $this->_pdo->errorInfo();
	} // END getErrorInfo


	public function lastInsertId()
	{
		return $this->_lastInsertId;
	} // END lastInsertId

	public function isDone() {
		return $this->_isDOne;
	}




}